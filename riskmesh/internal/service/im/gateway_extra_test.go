package im

import (
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/riskmesh/riskmesh/internal/service/user"
	"github.com/riskmesh/riskmesh/pkg/bus"
	"github.com/riskmesh/riskmesh/pkg/events"
	"github.com/riskmesh/riskmesh/pkg/httpapi"
)

func TestGatewayEventDeduplicationAndInvalidPayload(t *testing.T) {
	gateway := NewGateway(NewHub(nil), nil)
	if err := gateway.HandleEvent(t.Context(), events.Envelope{EventType: "IMMessageSent", Payload: []byte("{")}); err == nil {
		t.Fatal("invalid event payload should fail")
	}
	value := Message{MessageID: "msg-1", ConversationID: "cnv-1", ServerSeq: 1, SenderUserID: "usr-a", RecipientUserID: "usr-b", Type: MessageText, Body: "hello", CreatedAt: time.Now().UTC()}
	event, err := events.New("IMMessageSent", "im-service", "cnv-1", value)
	if err != nil {
		t.Fatal(err)
	}
	if err := gateway.HandleEvent(t.Context(), event); err != nil {
		t.Fatalf("handle event: %v", err)
	}
	if err := gateway.HandleEvent(t.Context(), event); err != nil {
		t.Fatalf("handle duplicate event: %v", err)
	}
	if !gateway.markSeen("msg-2") || gateway.markSeen("msg-2") {
		t.Fatal("message deduplication failed")
	}
	if err := gateway.HandleEvent(t.Context(), events.Envelope{EventType: "other", Payload: []byte("not-json")}); err != nil {
		t.Fatalf("unrelated event should be ignored: %v", err)
	}
}

func TestGatewayGlobalConnectionRoutesMessageAndReadReceipt(t *testing.T) {
	directory := newFakeDirectory(fakeUser("usr_alice", "NORMAL"), fakeUser("usr_bob", "NORMAL"))
	service := NewService(NewMemoryRepository(), directory, bus.NoopPublisher{}, nil)
	conversation, err := service.GetOrCreateConversation(t.Context(), "usr_alice", "usr_bob")
	if err != nil {
		t.Fatal(err)
	}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	mux := httpapi.NewMux("im-gateway", "test", logger, nil, nil)
	gateway := NewGateway(NewHub(logger), service)
	mux.Handle("GET /ws", gateway)
	server := httptest.NewServer(httpapi.Handler(mux, logger))
	defer server.Close()
	wsURL := "ws" + strings.TrimPrefix(server.URL, "http") + "/ws"
	alice, _, err := websocket.DefaultDialer.Dial(wsURL, http.Header{"X-Actor-User-ID": []string{"usr_alice"}})
	if err != nil {
		t.Fatal(err)
	}
	defer alice.Close()
	bob, _, err := websocket.DefaultDialer.Dial(wsURL, http.Header{"X-Actor-User-ID": []string{"usr_bob"}})
	if err != nil {
		t.Fatal(err)
	}
	defer bob.Close()

	if err := alice.WriteJSON(message{Type: WebSocketPresenceType, Payload: gatewayJSON(map[string]string{"conversationId": conversation.ConversationID, "userId": "usr_bob"})}); err != nil {
		t.Fatal(err)
	}
	_ = alice.SetReadDeadline(time.Now().Add(3 * time.Second))
	var presence serverMessage
	if err := alice.ReadJSON(&presence); err != nil {
		t.Fatalf("presence frame: %v", err)
	}
	if presence.Type != WebSocketFramePresence || !strings.Contains(string(presence.Payload), `"online":true`) {
		t.Fatalf("presence=%+v", presence)
	}
	if err := bob.Close(); err != nil {
		t.Fatal(err)
	}
	_ = alice.SetReadDeadline(time.Now().Add(3 * time.Second))
	if err := alice.ReadJSON(&presence); err != nil {
		t.Fatalf("offline frame: %v", err)
	}
	if presence.Type != WebSocketFramePresence || !strings.Contains(string(presence.Payload), `"online":false`) {
		t.Fatalf("offline presence=%+v", presence)
	}

	bob, _, err = websocket.DefaultDialer.Dial(wsURL, http.Header{"X-Actor-User-ID": []string{"usr_bob"}})
	if err != nil {
		t.Fatal(err)
	}
	defer bob.Close()
	_ = alice.SetReadDeadline(time.Now().Add(3 * time.Second))
	if err := alice.ReadJSON(&presence); err != nil {
		t.Fatalf("online frame after reconnect: %v", err)
	}
	if presence.Type != WebSocketFramePresence || !strings.Contains(string(presence.Payload), `"online":true`) {
		t.Fatalf("online presence after reconnect=%+v", presence)
	}

	payload := gatewayJSON(map[string]string{"conversationId": conversation.ConversationID, "body": "hello"})
	if err := alice.WriteJSON(message{Type: "TEXT", ClientMessageID: "global-1", Payload: payload}); err != nil {
		t.Fatal(err)
	}
	for name, connection := range map[string]*websocket.Conn{"alice": alice, "bob": bob} {
		_ = connection.SetReadDeadline(time.Now().Add(3 * time.Second))
		var frame serverMessage
		if err := connection.ReadJSON(&frame); err != nil {
			t.Fatalf("%s message frame: %v", name, err)
		}
		if frame.Type != WebSocketFrameMessage {
			t.Fatalf("%s message frame=%+v", name, frame)
		}
	}

	if err := bob.WriteJSON(message{Type: WebSocketReadType, Payload: gatewayJSON(map[string]any{"conversationId": conversation.ConversationID, "sequence": 1})}); err != nil {
		t.Fatal(err)
	}
	for name, connection := range map[string]*websocket.Conn{"alice": alice, "bob": bob} {
		_ = connection.SetReadDeadline(time.Now().Add(3 * time.Second))
		var frame serverMessage
		if err := connection.ReadJSON(&frame); err != nil {
			t.Fatalf("%s read frame: %v", name, err)
		}
		if frame.Type != WebSocketFrameRead {
			t.Fatalf("%s read frame=%+v", name, frame)
		}
	}
	history, err := service.ListMessages(t.Context(), "usr_alice", conversation.ConversationID, 0, 0, 10)
	if err != nil || len(history.Items) != 1 || !history.Items[0].Read {
		t.Fatalf("sender read state=%+v err=%v", history, err)
	}
}

func TestGatewayGroupMessageUsesPullSyncWithoutWebSocketFanout(t *testing.T) {
	directory := newFakeDirectory(
		fakeUser("usr_alice", user.AccountNormal),
		fakeUser("usr_bob", user.AccountNormal),
	)
	service := NewService(NewMemoryRepository(), directory, bus.NoopPublisher{}, nil)
	detail, err := service.CreateGroup(t.Context(), "usr_alice", CreateGroupInput{Name: "Risk Team", MemberIDs: []string{"usr_bob"}})
	if err != nil {
		t.Fatal(err)
	}
	conversation, err := service.GetGroupConversation(t.Context(), "usr_alice", detail.Group.GroupID)
	if err != nil {
		t.Fatal(err)
	}

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	mux := httpapi.NewMux("im-gateway", "test", logger, nil, nil)
	gateway := NewGateway(NewHub(logger), service)
	mux.Handle("GET /ws", gateway)
	server := httptest.NewServer(httpapi.Handler(mux, logger))
	defer server.Close()
	wsURL := "ws" + strings.TrimPrefix(server.URL, "http") + "/ws"
	alice, _, err := websocket.DefaultDialer.Dial(wsURL, http.Header{"X-Actor-User-ID": []string{"usr_alice"}})
	if err != nil {
		t.Fatal(err)
	}
	defer alice.Close()
	bob, _, err := websocket.DefaultDialer.Dial(wsURL, http.Header{"X-Actor-User-ID": []string{"usr_bob"}})
	if err != nil {
		t.Fatal(err)
	}
	defer bob.Close()

	initial, err := service.ListConversationUpdates(t.Context(), "usr_bob", "", 10)
	if err != nil || initial.NextCursor == "" {
		t.Fatalf("group sync bootstrap=%+v err=%v", initial, err)
	}
	value, err := service.SendMessage(t.Context(), SendMessageInput{ConversationID: conversation.ConversationID, SenderUserID: "usr_alice", ClientMessageID: "group-pull-1", Type: MessageText, Body: "hello group"})
	if err != nil {
		t.Fatal(err)
	}
	event, err := events.New(EventMessageSent, "im-service", conversation.ConversationID, value)
	if err != nil {
		t.Fatal(err)
	}
	if err := gateway.HandleEvent(t.Context(), event); err != nil {
		t.Fatal(err)
	}
	for name, connection := range map[string]*websocket.Conn{"alice": alice, "bob": bob} {
		_ = connection.SetReadDeadline(time.Now().Add(250 * time.Millisecond))
		var frame serverMessage
		if err := connection.ReadJSON(&frame); err == nil {
			t.Fatalf("%s unexpectedly received group message frame=%+v", name, frame)
		}
	}
	updates, err := service.ListConversationUpdates(t.Context(), "usr_bob", initial.NextCursor, 10)
	if err != nil || len(updates.Items) != 1 || updates.Items[0].LastMessageSeq != value.ServerSeq {
		t.Fatalf("group sync updates=%+v err=%v", updates, err)
	}
	history, err := service.ListMessages(t.Context(), "usr_bob", conversation.ConversationID, 0, 0, 10)
	if err != nil || len(history.Items) != 1 || history.Items[0].Body != "hello group" {
		t.Fatalf("group fetched history=%+v err=%v", history, err)
	}
	if _, err := service.MarkRead(t.Context(), "usr_bob", conversation.ConversationID, 1); err != nil {
		t.Fatal(err)
	}
	peerRead, err := service.GetPeerReadCursor(t.Context(), "usr_alice", conversation.ConversationID)
	if err != nil || peerRead.LastReadSeq != 1 {
		t.Fatalf("group peer read=%+v err=%v", peerRead, err)
	}
}

func TestPermissionErrorClassification(t *testing.T) {
	for _, err := range []error{ErrConversationAccess, user.ErrPermissionDenied, user.ErrUserDisabled} {
		if !IsPermissionError(err) {
			t.Fatalf("permission error was not classified: %v", err)
		}
	}
	if IsPermissionError(errors.New("wrapped")) {
		t.Fatal("unrelated error was classified as permission error")
	}
	if IsPermissionError(nil) {
		t.Fatal("nil should not be classified as permission error")
	}
}
