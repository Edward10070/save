package im

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/riskmesh/riskmesh/pkg/bus"
	"github.com/riskmesh/riskmesh/pkg/httpapi"
)

func TestGatewayReplaysAndPersistsMessages(t *testing.T) {
	directory := newFakeDirectory(fakeUser("usr_alice", "NORMAL"), fakeUser("usr_bob", "NORMAL"))
	service := NewService(NewMemoryRepository(), directory, bus.NoopPublisher{}, nil)
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	mux := httpapi.NewMux("im-gateway", "test", logger, nil, nil)
	mux.Handle("GET /ws", NewGateway(NewHub(logger), service))
	server := httptest.NewServer(httpapi.Handler(mux, logger))
	defer server.Close()
	wsURL := "ws" + server.URL[len("http"):] + "/ws?recipientUserId=usr_bob"
	header := http.Header{"X-Actor-User-ID": []string{"usr_alice"}}
	conn, response, err := websocket.DefaultDialer.Dial(wsURL, header)
	if err != nil {
		if response != nil {
			t.Fatalf("dial status=%d err=%v", response.StatusCode, err)
		}
		t.Fatal(err)
	}
	defer conn.Close()
	_ = conn.SetReadDeadline(time.Now().Add(3 * time.Second))
	var history serverMessage
	if err := conn.ReadJSON(&history); err != nil {
		t.Fatalf("read history: %v", err)
	}
	if history.Type != "history" {
		t.Fatalf("first frame=%+v", history)
	}
	if err := conn.WriteJSON(message{Type: "TEXT", ClientMessageID: "ws-1", Payload: gatewayJSON(map[string]string{"body": "hello websocket"})}); err != nil {
		t.Fatalf("write websocket message: %v", err)
	}
	var delivered serverMessage
	if err := conn.ReadJSON(&delivered); err != nil {
		t.Fatalf("read delivered: %v", err)
	}
	if delivered.Type != "message" || delivered.ServerSeq != 1 {
		t.Fatalf("delivered=%+v", delivered)
	}
	page, err := service.ListConversations(t.Context(), "usr_alice", "", 10)
	if err != nil || len(page.Items) != 1 {
		t.Fatalf("conversation persistence err=%v page=%+v", err, page)
	}
	encoded := url.QueryEscape(page.Items[0].ConversationID)
	if encoded == "" {
		t.Fatal("conversation id was empty")
	}
}
