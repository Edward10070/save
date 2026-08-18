package im

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/riskmesh/riskmesh/pkg/events"
	"github.com/riskmesh/riskmesh/pkg/httpapi"
)

type capturePublisher struct {
	mu     sync.Mutex
	events []capturedEvent
}

type capturedEvent struct {
	topic string
	event events.Envelope
}

func (p *capturePublisher) Publish(_ context.Context, topic string, event events.Envelope) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.events = append(p.events, capturedEvent{topic: topic, event: event})
	return nil
}

func (p *capturePublisher) Close() error { return nil }

func (p *capturePublisher) snapshot() []capturedEvent {
	p.mu.Lock()
	defer p.mu.Unlock()
	return append([]capturedEvent(nil), p.events...)
}

func findCapturedEvent(p *capturePublisher, eventType string) (events.Envelope, bool) {
	for _, item := range p.snapshot() {
		if item.event.EventType == eventType {
			return item.event, true
		}
	}
	return events.Envelope{}, false
}

func findRejectedEventByRequestID(p *capturePublisher, requestID string) (MessageRejected, bool) {
	for _, item := range p.snapshot() {
		if item.event.EventType != EventMessageRejected {
			continue
		}
		var rejected MessageRejected
		if err := json.Unmarshal(item.event.Payload, &rejected); err == nil && rejected.RequestID == requestID {
			return rejected, true
		}
	}
	return MessageRejected{}, false
}

func TestHandleCommandPublishesDurableMessageReadAndRejectEvents(t *testing.T) {
	publisher := &capturePublisher{}
	directory := newFakeDirectory(fakeUser("usr_alice", "NORMAL"), fakeUser("usr_bob", "NORMAL"))
	service := NewService(NewMemoryRepository(), directory, publisher, nil)
	conversation, err := service.GetOrCreateConversation(t.Context(), "usr_alice", "usr_bob")
	if err != nil {
		t.Fatal(err)
	}
	command, err := events.New("IMSendMessageRequested", "im-gateway", conversation.ConversationID, SendMessageCommand{RequestID: "req-1", Input: SendMessageInput{ConversationID: conversation.ConversationID, SenderUserID: "usr_alice", RecipientUserID: "usr_bob", ClientMessageID: "client-1", Type: MessageImage, Content: MessageContent{URL: "https://cdn.example/a.webp", Width: 64, Height: 64}, Mentions: []MessageMention{{UserID: "usr_bob", Start: 0, Length: 4}}}})
	if err != nil {
		t.Fatal(err)
	}
	if err := service.HandleCommand(t.Context(), command); err != nil {
		t.Fatalf("handle send command: %v", err)
	}
	sent, ok := findCapturedEvent(publisher, "IMMessageSent")
	if !ok || sent.PartitionKey != conversation.ConversationID {
		t.Fatalf("durable event missing: %+v", publisher.snapshot())
	}
	var message Message
	if err := json.Unmarshal(sent.Payload, &message); err != nil || message.Type != MessageImage || message.Content.URL == "" || len(message.Mentions) != 1 {
		t.Fatalf("durable message=%+v err=%v", message, err)
	}

	readCommand, err := events.New("IMMarkReadRequested", "im-gateway", conversation.ConversationID, MarkReadCommand{RequestID: "read-1", ConversationID: conversation.ConversationID, UserID: "usr_bob", Sequence: 1})
	if err != nil {
		t.Fatal(err)
	}
	if err := service.HandleCommand(t.Context(), readCommand); err != nil {
		t.Fatalf("handle read command: %v", err)
	}
	updated, ok := findCapturedEvent(publisher, "IMReadUpdated")
	if !ok {
		t.Fatalf("read event missing: %+v", publisher.snapshot())
	}
	var readPayload struct {
		RequestID string     `json:"requestId"`
		Cursor    ReadCursor `json:"cursor"`
	}
	if err := json.Unmarshal(updated.Payload, &readPayload); err != nil || readPayload.RequestID != "read-1" || readPayload.Cursor.LastReadSeq != 1 {
		t.Fatalf("read payload=%+v err=%v", readPayload, err)
	}

	retractCommand, err := events.New(CommandRetract, "im-gateway", conversation.ConversationID, RetractMessageCommand{RequestID: "retract-1", ConversationID: conversation.ConversationID, UserID: "usr_alice", MessageID: message.MessageID, ClientMessageID: "retract-client-1"})
	if err != nil {
		t.Fatal(err)
	}
	if err := service.HandleCommand(t.Context(), retractCommand); err != nil {
		t.Fatalf("handle retract command: %v", err)
	}
	retractedEvent, ok := findCapturedEvent(publisher, EventMessageRetracted)
	if !ok {
		t.Fatalf("retraction event missing: %+v", publisher.snapshot())
	}
	var retracted Message
	if err := json.Unmarshal(retractedEvent.Payload, &retracted); err != nil || retracted.Status != MessageStatusRetracted || retracted.Body != "" || !retracted.Deleted {
		t.Fatalf("retracted=%+v err=%v", retracted, err)
	}
	unauthorizedRetract, err := events.New(CommandRetract, "im-gateway", conversation.ConversationID, RetractMessageCommand{RequestID: "retract-2", ConversationID: conversation.ConversationID, UserID: "usr_bob", MessageID: message.MessageID})
	if err != nil {
		t.Fatal(err)
	}
	if err := service.HandleCommand(t.Context(), unauthorizedRetract); err != nil {
		t.Fatalf("handle unauthorized retract command: %v", err)
	}
	if rejected, ok := findRejectedEventByRequestID(publisher, "retract-2"); !ok || rejected.Code == "" {
		t.Fatalf("unauthorized retraction was not rejected: %+v", publisher.snapshot())
	}

	rejectedCommand, err := events.New("IMSendMessageRequested", "im-gateway", conversation.ConversationID, SendMessageCommand{RequestID: "req-bad", Input: SendMessageInput{ConversationID: conversation.ConversationID, SenderUserID: "usr_alice", ClientMessageID: "client-bad", Type: MessageText}})
	if err != nil {
		t.Fatal(err)
	}
	if err := service.HandleCommand(t.Context(), rejectedCommand); err != nil {
		t.Fatalf("handle invalid command: %v", err)
	}
	rejected, ok := findRejectedEventByRequestID(publisher, "req-bad")
	if !ok {
		t.Fatalf("rejection event missing: %+v", publisher.snapshot())
	}
	if rejected.UserID != "usr_alice" || rejected.Code == "" {
		t.Fatalf("rejection=%+v", rejected)
	}
}

func TestGatewayKafkaCommandRoundTripRoutesByUser(t *testing.T) {
	publisher := &capturePublisher{}
	directory := newFakeDirectory(fakeUser("usr_alice", "NORMAL"), fakeUser("usr_bob", "NORMAL"))
	service := NewService(NewMemoryRepository(), directory, publisher, nil)
	gateway := NewGatewayWithPublisher(NewHub(slog.New(slog.NewTextHandler(io.Discard, nil))), service, publisher)
	mux := httpapi.NewMux("im-gateway", "test", slog.New(slog.NewTextHandler(io.Discard, nil)), nil, nil)
	mux.Handle("GET /ws", gateway)
	server := httptest.NewServer(httpapi.Handler(mux, slog.New(slog.NewTextHandler(io.Discard, nil))))
	defer server.Close()

	wsURL := "ws" + strings.TrimPrefix(server.URL, "http") + "/ws?recipientUserId=usr_bob"
	connection, response, err := websocket.DefaultDialer.Dial(wsURL, http.Header{"X-Actor-User-ID": []string{"usr_alice"}})
	if err != nil {
		if response != nil {
			t.Fatalf("dial status=%d err=%v", response.StatusCode, err)
		}
		t.Fatal(err)
	}
	defer connection.Close()
	_ = connection.SetReadDeadline(time.Now().Add(3 * time.Second))
	var history serverMessage
	if err := connection.ReadJSON(&history); err != nil || history.Type != "history" {
		t.Fatalf("history=%+v err=%v", history, err)
	}
	if err := connection.WriteJSON(message{Type: "TEXT", ClientMessageID: "client-async", Payload: gatewayJSON(map[string]string{"body": "async hello"})}); err != nil {
		t.Fatal(err)
	}
	var accepted serverMessage
	if err := connection.ReadJSON(&accepted); err != nil || accepted.Type != "accepted" {
		t.Fatalf("accepted=%+v err=%v", accepted, err)
	}
	requested, ok := findCapturedEvent(publisher, "IMSendMessageRequested")
	if !ok {
		t.Fatalf("command event missing: %+v", publisher.snapshot())
	}
	if err := service.HandleCommand(t.Context(), requested); err != nil {
		t.Fatal(err)
	}
	sent, ok := findCapturedEvent(publisher, "IMMessageSent")
	if !ok {
		t.Fatalf("message event missing: %+v", publisher.snapshot())
	}
	if err := gateway.HandleEvent(t.Context(), sent); err != nil {
		t.Fatal(err)
	}
	var delivered serverMessage
	if err := connection.ReadJSON(&delivered); err != nil {
		t.Fatalf("delivered: %v", err)
	}
	if delivered.Type != "message" || delivered.ClientMessageID != "client-async" {
		t.Fatalf("delivered=%+v", delivered)
	}
	var deliveredMessage Message
	if err := json.Unmarshal(delivered.Payload, &deliveredMessage); err != nil {
		t.Fatal(err)
	}
	if err := connection.WriteJSON(message{Type: WebSocketRetractType, ClientMessageID: "retract-async", Payload: gatewayJSON(map[string]string{"messageId": deliveredMessage.MessageID})}); err != nil {
		t.Fatal(err)
	}
	var retractAccepted serverMessage
	if err := connection.ReadJSON(&retractAccepted); err != nil || retractAccepted.Type != WebSocketFrameAccepted {
		t.Fatalf("retract accepted=%+v err=%v", retractAccepted, err)
	}
	retractRequested, ok := findCapturedEvent(publisher, CommandRetract)
	if !ok {
		t.Fatalf("retract command missing: %+v", publisher.snapshot())
	}
	if err := service.HandleCommand(t.Context(), retractRequested); err != nil {
		t.Fatal(err)
	}
	retractedEvent, ok := findCapturedEvent(publisher, EventMessageRetracted)
	if !ok {
		t.Fatalf("async retraction event missing: %+v", publisher.snapshot())
	}
	if err := gateway.HandleEvent(t.Context(), retractedEvent); err != nil {
		t.Fatal(err)
	}
	var retractedFrame serverMessage
	if err := connection.ReadJSON(&retractedFrame); err != nil {
		t.Fatalf("retracted frame: %v", err)
	}
	if retractedFrame.Type != WebSocketFrameRetracted || retractedFrame.ClientMessageID != "client-async" {
		t.Fatalf("retracted frame=%+v", retractedFrame)
	}
}
