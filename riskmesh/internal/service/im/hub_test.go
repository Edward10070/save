package im

import (
	"io"
	"log/slog"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/websocket"
	"github.com/riskmesh/riskmesh/pkg/httpapi"
)

func TestHubWorksThroughHTTPMiddleware(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	hub := NewHub(logger)
	mux := httpapi.NewMux("im-gateway", "test", logger, nil, nil)
	mux.Handle("GET /ws", hub)
	server := httptest.NewServer(httpapi.Handler(mux, logger))
	defer server.Close()

	connectionURL := "ws" + strings.TrimPrefix(server.URL, "http") + "/ws?roomId=room-test"
	conn, _, err := websocket.DefaultDialer.Dial(connectionURL, nil)
	if err != nil {
		t.Fatalf("dial websocket: %v", err)
	}
	defer conn.Close()

	if err := conn.WriteJSON(map[string]any{"type": "TEXT", "payload": map[string]string{"body": "hello"}}); err != nil {
		t.Fatalf("write websocket message: %v", err)
	}
	var response serverMessage
	if err := conn.ReadJSON(&response); err != nil {
		t.Fatalf("read websocket message: %v", err)
	}
	if response.Type != "TEXT" || response.ServerSeq == 0 {
		t.Fatalf("unexpected websocket response: %+v", response)
	}
}
