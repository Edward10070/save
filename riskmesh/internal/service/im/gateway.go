package im

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
	"github.com/riskmesh/riskmesh/pkg/bus"
	"github.com/riskmesh/riskmesh/pkg/events"
	"github.com/riskmesh/riskmesh/pkg/httpapi"
)

type GatewayService interface {
	GetOrCreateConversation(context.Context, string, string) (Conversation, error)
	GetConversation(context.Context, string) (Conversation, error)
	ListMessages(context.Context, string, string, int64, int64, int) (MessagePage, error)
	SendMessage(context.Context, SendMessageInput) (Message, error)
	MarkRead(context.Context, string, string, int64) (ReadCursor, error)
	RetractMessage(context.Context, string, string, string) (Message, error)
}

type Gateway struct {
	hub              *Hub
	service          GatewayService
	commandPublisher bus.Publisher
	seenMu           sync.Mutex
	seen             map[string]time.Time
}

func NewGateway(hub *Hub, service GatewayService) *Gateway {
	return NewGatewayWithPublisher(hub, service, nil)
}

func NewGatewayWithPublisher(hub *Hub, service GatewayService, publisher bus.Publisher) *Gateway {
	return &Gateway{hub: hub, service: service, commandPublisher: publisher, seen: make(map[string]time.Time)}
}

func (g *Gateway) HandleEvent(_ context.Context, event events.Envelope) error {
	if event.EventType == EventMessageRejected {
		var rejected MessageRejected
		if err := json.Unmarshal(event.Payload, &rejected); err != nil {
			return err
		}
		if rejected.UserID != "" {
			g.hub.broadcastUser(rejected.UserID, serverMessage{Type: WebSocketFrameError, ClientMessageID: rejected.ClientMessageID, Payload: gatewayJSON(map[string]string{"code": rejected.Code, "message": rejected.Message}), CreatedAt: time.Now().UTC()})
		}
		return nil
	}
	if event.EventType == EventReadUpdated {
		var updated struct {
			RequestID string     `json:"requestId"`
			Cursor    ReadCursor `json:"cursor"`
		}
		if err := json.Unmarshal(event.Payload, &updated); err != nil {
			return err
		}
		g.broadcastReadCursor(updated.Cursor)
		return nil
	}
	if event.EventType == EventMessageRetracted {
		var value Message
		if err := json.Unmarshal(event.Payload, &value); err != nil {
			return err
		}
		// Group messages are pulled by sequence. Retraction metadata is
		// persisted and will be observed by the same conversation update feed;
		// do not fan it out to every group member here.
		if value.GroupID != "" {
			return nil
		}
		if value.MessageID == "" || !g.markSeen("retracted:"+value.MessageID) {
			return nil
		}
		g.broadcastMessage(value, serverMessage{ServerSeq: uint64(value.ServerSeq), Type: WebSocketFrameRetracted, ClientMessageID: value.ClientMessageID, Payload: gatewayJSON(value), CreatedAt: value.UpdatedAt})
		return nil
	}
	if event.EventType != EventMessageSent {
		return nil
	}
	var value Message
	if err := json.Unmarshal(event.Payload, &value); err != nil {
		return err
	}
	if value.MessageID == "" || !g.markSeen(value.MessageID) {
		return nil
	}
	if value.GroupID != "" {
		// A group event is a durable write notification for the pull feed. The
		// gateway deliberately does not broadcast it to N member sockets.
		return nil
	}
	frame := serverMessage{ServerSeq: uint64(value.ServerSeq), Type: WebSocketFrameMessage, ClientMessageID: value.ClientMessageID, Payload: gatewayJSON(value), CreatedAt: value.CreatedAt}
	g.broadcastMessage(value, frame)
	return nil
}

func (g *Gateway) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	actorID := strings.TrimSpace(r.Header.Get("X-Actor-User-ID"))
	if actorID == "" {
		actorID = strings.TrimSpace(r.URL.Query().Get("actorUserId"))
	}
	recipientID := strings.TrimSpace(r.URL.Query().Get("recipientUserId"))
	if actorID == "" {
		httpapi.JSONError(w, http.StatusUnauthorized, "actor_required", "X-Actor-User-ID or actorUserId is required")
		return
	}
	roomID := ""
	if recipientID != "" {
		conversation, err := g.service.GetOrCreateConversation(r.Context(), actorID, recipientID)
		if err != nil {
			httpapi.JSONError(w, http.StatusForbidden, "conversation_denied", err.Error())
			return
		}
		roomID = conversation.ConversationID
	}
	upgrader := websocket.Upgrader{ReadBufferSize: 4096, WriteBufferSize: 4096, CheckOrigin: func(*http.Request) bool { return true }}
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	connected := &client{conn: conn}
	connected.userID = actorID
	g.hub.join(roomID, connected)
	defer func() { g.hub.leave(roomID, connected); _ = conn.Close() }()

	if roomID != "" {
		history, err := g.service.ListMessages(r.Context(), actorID, roomID, 0, 0, DefaultIMPageLimit)
		if err == nil {
			g.write(connected, serverMessage{Type: WebSocketFrameHistory, Payload: gatewayJSON(history), CreatedAt: time.Now().UTC()})
		}
	}
	_ = conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	conn.SetPongHandler(func(string) error { return conn.SetReadDeadline(time.Now().Add(60 * time.Second)) })
	for {
		var incoming message
		if err := conn.ReadJSON(&incoming); err != nil {
			return
		}
		payload := gatewayPayload{}
		if err := json.Unmarshal(incoming.Payload, &payload); err != nil {
			g.writeError(connected, "invalid_payload", err.Error())
			continue
		}
		if strings.EqualFold(strings.TrimSpace(incoming.Type), WebSocketPresenceType) {
			if g.service == nil {
				g.writeError(connected, "presence_unavailable", "presence service is unavailable")
				continue
			}
			targetUserID := strings.TrimSpace(payload.UserID)
			if targetUserID == "" {
				targetUserID = strings.TrimSpace(payload.RecipientUserID)
			}
			conversationID := roomID
			if conversationID == "" {
				conversationID = payload.ConversationID
			}
			if targetUserID == "" || conversationID == "" {
				g.writeError(connected, MessageErrorInvalid, "conversationId and userId are required")
				continue
			}
			conversation, err := g.service.GetConversation(r.Context(), conversationID)
			if err != nil || !conversation.HasParticipant(actorID) || !conversation.HasParticipant(targetUserID) {
				g.writeError(connected, "presence_denied", "presence is only available for conversation participants")
				continue
			}
			g.hub.watchPresence(targetUserID, connected)
			g.write(connected, serverMessage{Type: WebSocketFramePresence, Payload: gatewayJSON(map[string]any{"userId": targetUserID, "online": g.hub.online(r.Context(), targetUserID)}), CreatedAt: time.Now().UTC()})
			continue
		}
		if strings.EqualFold(strings.TrimSpace(incoming.Type), WebSocketReadType) {
			var readPayload struct {
				Sequence int64 `json:"sequence"`
			}
			if err := json.Unmarshal(incoming.Payload, &readPayload); err != nil {
				g.writeError(connected, "invalid_payload", err.Error())
				continue
			}
			conversationID := roomID
			if conversationID == "" {
				conversationID = payload.ConversationID
			}
			if conversationID == "" {
				g.writeError(connected, MessageErrorInvalid, "conversationId is required")
				continue
			}
			if g.commandPublisher != nil {
				if err := g.publishReadCommand(r.Context(), conversationID, actorID, readPayload.Sequence); err != nil {
					g.writeError(connected, "publish_failed", err.Error())
					continue
				}
				g.write(connected, serverMessage{Type: WebSocketFrameAccepted, Payload: gatewayJSON(map[string]any{"type": WebSocketReadType, "sequence": readPayload.Sequence}), CreatedAt: time.Now().UTC()})
				continue
			}
			cursor, err := g.service.MarkRead(r.Context(), actorID, conversationID, readPayload.Sequence)
			if err != nil {
				g.writeError(connected, "read_failed", err.Error())
				continue
			}
			g.broadcastReadCursor(cursor)
			continue
		}
		if strings.EqualFold(strings.TrimSpace(incoming.Type), WebSocketRetractType) {
			if payload.MessageID == "" {
				g.writeError(connected, MessageErrorInvalid, "messageId is required", incoming.ClientMessageID)
				continue
			}
			conversationID := roomID
			if conversationID == "" {
				conversationID = payload.ConversationID
			}
			if conversationID == "" {
				g.writeError(connected, MessageErrorInvalid, "conversationId is required", incoming.ClientMessageID)
				continue
			}
			if g.commandPublisher != nil {
				if err := g.publishRetractCommand(r.Context(), conversationID, actorID, payload.MessageID, incoming.ClientMessageID); err != nil {
					g.writeError(connected, "publish_failed", err.Error(), incoming.ClientMessageID)
					continue
				}
				g.write(connected, serverMessage{Type: WebSocketFrameAccepted, ClientMessageID: incoming.ClientMessageID, Payload: gatewayJSON(map[string]any{"type": WebSocketRetractType, "messageId": payload.MessageID}), CreatedAt: time.Now().UTC()})
				continue
			}
			value, err := g.service.RetractMessage(r.Context(), actorID, conversationID, payload.MessageID)
			if err != nil {
				g.writeError(connected, MessageErrorInvalid, err.Error(), incoming.ClientMessageID)
				continue
			}
			g.broadcastMessage(value, serverMessage{ServerSeq: uint64(value.ServerSeq), Type: WebSocketFrameRetracted, ClientMessageID: value.ClientMessageID, Payload: gatewayJSON(value), CreatedAt: value.UpdatedAt})
			continue
		}
		messageType, err := ParseMessageType(incoming.Type)
		if err != nil {
			g.writeError(connected, MessageErrorInvalid, "unsupported message type", incoming.ClientMessageID)
			continue
		}
		conversationID := roomID
		if conversationID == "" {
			conversationID = payload.ConversationID
		}
		if conversationID == "" && payload.RecipientUserID != "" {
			conversation, err := g.service.GetOrCreateConversation(r.Context(), actorID, payload.RecipientUserID)
			if err != nil {
				g.writeError(connected, "conversation_denied", err.Error(), incoming.ClientMessageID)
				continue
			}
			conversationID = conversation.ConversationID
		}
		if conversationID == "" {
			g.writeError(connected, MessageErrorInvalid, "conversationId or recipientUserId is required", incoming.ClientMessageID)
			continue
		}
		input := SendMessageInput{ConversationID: conversationID, SenderUserID: actorID, RecipientUserID: payload.RecipientUserID, ClientMessageID: incoming.ClientMessageID, Type: messageType, Category: payload.Category, Body: payload.Body, Content: payload.Content, Mentions: payload.Mentions, ReplyToMessageID: payload.ReplyToMessageID}
		if g.commandPublisher != nil {
			if err := g.publishMessageCommand(r.Context(), SendMessageCommand{RequestID: uuid.NewString(), Input: input}); err != nil {
				g.writeError(connected, "publish_failed", err.Error(), incoming.ClientMessageID)
				continue
			}
			g.write(connected, serverMessage{Type: WebSocketFrameAccepted, ClientMessageID: incoming.ClientMessageID, Payload: gatewayJSON(map[string]any{"clientMessageId": incoming.ClientMessageID}), CreatedAt: time.Now().UTC()})
			continue
		}
		value, err := g.service.SendMessage(r.Context(), input)
		if err != nil {
			g.writeError(connected, "send_failed", err.Error(), incoming.ClientMessageID)
			continue
		}
		if g.markSeen(value.MessageID) {
			if value.GroupID == "" {
				g.broadcastMessage(value, serverMessage{ServerSeq: uint64(value.ServerSeq), Type: WebSocketFrameMessage, ClientMessageID: value.ClientMessageID, Payload: gatewayJSON(value), CreatedAt: value.CreatedAt})
			}
		}
	}
}

func (g *Gateway) publishMessageCommand(ctx context.Context, command SendMessageCommand) error {
	event, err := events.New(CommandSendMessage, "im-gateway", command.Input.ConversationID, command)
	if err != nil {
		return err
	}
	event.PartitionKey = command.Input.ConversationID
	return g.commandPublisher.Publish(ctx, CommandsTopic, event)
}

func (g *Gateway) publishReadCommand(ctx context.Context, conversationID, userID string, sequence int64) error {
	command := MarkReadCommand{RequestID: uuid.NewString(), ConversationID: conversationID, UserID: userID, Sequence: sequence}
	event, err := events.New(CommandMarkRead, "im-gateway", conversationID, command)
	if err != nil {
		return err
	}
	event.PartitionKey = conversationID
	return g.commandPublisher.Publish(ctx, CommandsTopic, event)
}

func (g *Gateway) publishRetractCommand(ctx context.Context, conversationID, userID, messageID, clientMessageID string) error {
	command := RetractMessageCommand{RequestID: uuid.NewString(), ConversationID: conversationID, UserID: userID, MessageID: messageID, ClientMessageID: clientMessageID}
	event, err := events.New(CommandRetract, "im-gateway", conversationID, command)
	if err != nil {
		return err
	}
	event.PartitionKey = conversationID
	return g.commandPublisher.Publish(ctx, CommandsTopic, event)
}

type gatewayPayload struct {
	ConversationID   string           `json:"conversationId,omitempty"`
	UserID           string           `json:"userId,omitempty"`
	RecipientUserID  string           `json:"recipientUserId,omitempty"`
	MessageID        string           `json:"messageId,omitempty"`
	Category         MessageCategory  `json:"category,omitempty"`
	Body             string           `json:"body,omitempty"`
	Content          MessageContent   `json:"content,omitempty"`
	Mentions         []MessageMention `json:"mentions,omitempty"`
	ReplyToMessageID string           `json:"replyToMessageId,omitempty"`
}

func (g *Gateway) write(connected *client, value serverMessage) {
	_ = connected.enqueue(value)
}

func (g *Gateway) writeError(connected *client, code, message string, clientMessageIDs ...string) {
	frame := serverMessage{Type: "error", Payload: gatewayJSON(map[string]string{"code": code, "message": message}), CreatedAt: time.Now().UTC()}
	if len(clientMessageIDs) > 0 {
		frame.ClientMessageID = clientMessageIDs[0]
	}
	g.write(connected, frame)
}

func (g *Gateway) broadcastMessage(value Message, frame serverMessage) {
	if value.SenderUserID != "" || value.RecipientUserID != "" {
		g.hub.broadcastUser(value.SenderUserID, frame)
		if value.RecipientUserID != value.SenderUserID {
			g.hub.broadcastUser(value.RecipientUserID, frame)
		}
		return
	}
	g.hub.broadcast(value.ConversationID, frame)
}

func (g *Gateway) broadcastReadCursor(cursor ReadCursor) {
	frame := serverMessage{Type: WebSocketFrameRead, Payload: gatewayJSON(cursor), CreatedAt: cursor.UpdatedAt}
	if g.service == nil {
		g.hub.broadcastUser(cursor.UserID, frame)
		return
	}
	conversation, err := g.service.GetConversation(context.Background(), cursor.ConversationID)
	if err != nil {
		g.hub.broadcastUser(cursor.UserID, frame)
		return
	}
	if conversation.Kind == ConversationGroup {
		// Group read state is pulled by the active conversation. A read receipt
		// must not become another N-member WebSocket fanout path.
		return
	}
	g.hub.broadcastUser(conversation.ParticipantA, frame)
	if conversation.ParticipantB != conversation.ParticipantA {
		g.hub.broadcastUser(conversation.ParticipantB, frame)
	}
}

func gatewayJSON(value any) json.RawMessage {
	data, _ := json.Marshal(value)
	return data
}

func (g *Gateway) markSeen(messageID string) bool {
	now := time.Now()
	g.seenMu.Lock()
	defer g.seenMu.Unlock()
	for id, seenAt := range g.seen {
		if now.Sub(seenAt) > 10*time.Minute {
			delete(g.seen, id)
		}
	}
	if _, ok := g.seen[messageID]; ok {
		return false
	}
	g.seen[messageID] = now
	return true
}
