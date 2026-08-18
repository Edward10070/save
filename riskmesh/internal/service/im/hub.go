package im

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
	"github.com/riskmesh/riskmesh/pkg/httpapi"
)

type Hub struct {
	mu        sync.RWMutex
	rooms     map[string]map[*client]struct{}
	users     map[string]map[*client]struct{}
	watchers  map[string]map[*client]struct{}
	serverSeq atomic.Uint64
	logger    *slog.Logger
	presence  PresenceStore
}

func NewHub(logger *slog.Logger) *Hub {
	return NewHubWithPresence(logger, nil)
}

func NewHubWithPresence(logger *slog.Logger, presence PresenceStore) *Hub {
	return &Hub{rooms: make(map[string]map[*client]struct{}), users: make(map[string]map[*client]struct{}), watchers: make(map[string]map[*client]struct{}), logger: logger, presence: presence}
}

type client struct {
	conn    *websocket.Conn
	userID  string
	id      string
	send    chan serverMessage
	stateMu sync.RWMutex
	closed  bool
}

type message struct {
	Type            string          `json:"type"`
	ClientMessageID string          `json:"clientMessageId,omitempty"`
	Payload         json.RawMessage `json:"payload,omitempty"`
}

type serverMessage struct {
	ServerSeq       uint64          `json:"serverSeq"`
	Type            string          `json:"type"`
	ClientMessageID string          `json:"clientMessageId,omitempty"`
	Payload         json.RawMessage `json:"payload,omitempty"`
	CreatedAt       time.Time       `json:"createdAt"`
}

func (h *Hub) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	roomID := r.URL.Query().Get("roomId")
	if roomID == "" {
		httpapi.JSONError(w, http.StatusBadRequest, "missing_room_id", "roomId is required")
		return
	}
	upgrader := websocket.Upgrader{ReadBufferSize: 4096, WriteBufferSize: 4096, CheckOrigin: func(*http.Request) bool { return true }}
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	actorID := strings.TrimSpace(r.Header.Get("X-Actor-User-ID"))
	if actorID == "" {
		actorID = strings.TrimSpace(r.URL.Query().Get("actorUserId"))
	}
	connected := &client{conn: conn, userID: actorID, id: uuid.NewString()}
	h.join(roomID, connected)
	defer func() {
		h.leave(roomID, connected)
		_ = conn.Close()
	}()
	_ = conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	conn.SetPongHandler(func(string) error { return conn.SetReadDeadline(time.Now().Add(60 * time.Second)) })
	for {
		var incoming message
		if err := conn.ReadJSON(&incoming); err != nil {
			return
		}
		outgoing := serverMessage{ServerSeq: h.serverSeq.Add(1), Type: incoming.Type, Payload: incoming.Payload, CreatedAt: time.Now().UTC()}
		h.broadcast(roomID, outgoing)
	}
}

func (h *Hub) join(roomID string, connected *client) {
	if connected.id == "" {
		connected.id = uuid.NewString()
	}
	if connected.send == nil {
		connected.send = make(chan serverMessage, WebSocketClientQueueSize)
		go h.writePump(connected)
	}
	wasOnline := false
	globalChecked := false
	if h.presence != nil && connected.userID != "" {
		if globalOnline, err := h.presence.IsOnline(context.Background(), connected.userID); err == nil {
			wasOnline = globalOnline
			globalChecked = true
		}
	}
	h.mu.Lock()
	if !globalChecked {
		wasOnline = len(h.users[connected.userID]) > 0
	}
	if h.rooms[roomID] == nil {
		h.rooms[roomID] = make(map[*client]struct{})
	}
	h.rooms[roomID][connected] = struct{}{}
	if connected.userID != "" {
		if h.users[connected.userID] == nil {
			h.users[connected.userID] = make(map[*client]struct{})
		}
		h.users[connected.userID][connected] = struct{}{}
	}
	h.mu.Unlock()
	if h.presence != nil && connected.userID != "" {
		if err := h.presence.SetOnline(context.Background(), connected.userID, connected.id); err != nil && h.logger != nil {
			h.logger.Warn("presence_online_failed", "user_id", connected.userID, "error", err)
		}
	}
	if connected.userID != "" && !wasOnline {
		h.broadcastPresence(connected.userID, true)
	}
}

func (h *Hub) leave(roomID string, connected *client) {
	h.mu.Lock()
	delete(h.rooms[roomID], connected)
	if len(h.rooms[roomID]) == 0 {
		delete(h.rooms, roomID)
	}
	if connected.userID != "" {
		delete(h.users[connected.userID], connected)
		if len(h.users[connected.userID]) == 0 {
			delete(h.users, connected.userID)
		}
	}
	for userID, watchers := range h.watchers {
		delete(watchers, connected)
		if len(watchers) == 0 {
			delete(h.watchers, userID)
		}
	}
	becameOffline := connected.userID != "" && len(h.users[connected.userID]) == 0
	h.mu.Unlock()
	if h.presence != nil && connected.userID != "" {
		if err := h.presence.SetOffline(context.Background(), connected.userID, connected.id); err != nil && h.logger != nil {
			h.logger.Warn("presence_offline_failed", "user_id", connected.userID, "error", err)
		}
		if globalOnline, err := h.presence.IsOnline(context.Background(), connected.userID); err == nil {
			becameOffline = !globalOnline
		}
	}
	connected.stop()
	if becameOffline {
		h.broadcastPresence(connected.userID, false)
	}
}

func (h *Hub) isOnline(userID string) bool {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.users[userID]) > 0
}

func (h *Hub) online(ctx context.Context, userID string) bool {
	if h.presence != nil {
		if online, err := h.presence.IsOnline(ctx, userID); err == nil {
			return online
		}
	}
	return h.isOnline(userID)
}

func (h *Hub) watchPresence(userID string, connected *client) {
	if userID == "" {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	for watchedUserID, watchers := range h.watchers {
		delete(watchers, connected)
		if len(watchers) == 0 {
			delete(h.watchers, watchedUserID)
		}
	}
	if h.watchers[userID] == nil {
		h.watchers[userID] = make(map[*client]struct{})
	}
	h.watchers[userID][connected] = struct{}{}
}

func (h *Hub) broadcastPresence(userID string, online bool) {
	value := serverMessage{Type: WebSocketFramePresence, Payload: gatewayJSON(map[string]any{"userId": userID, "online": online}), CreatedAt: time.Now().UTC()}
	h.mu.RLock()
	connections := make([]*client, 0, len(h.watchers[userID]))
	for connected := range h.watchers[userID] {
		connections = append(connections, connected)
	}
	h.mu.RUnlock()
	for _, connected := range connections {
		if !connected.enqueue(value) && h.logger != nil {
			h.logger.Warn("websocket_presence_queue_full", "user_id", userID)
		}
	}
}

func (h *Hub) broadcastUser(userID string, value serverMessage) {
	h.mu.RLock()
	connections := make([]*client, 0, len(h.users[userID]))
	for connected := range h.users[userID] {
		connections = append(connections, connected)
	}
	h.mu.RUnlock()
	for _, connected := range connections {
		if !connected.enqueue(value) && h.logger != nil {
			h.logger.Warn("websocket_queue_full", "user_id", userID)
		}
	}
}

func (h *Hub) broadcast(roomID string, value serverMessage) {
	h.mu.RLock()
	connections := make([]*client, 0, len(h.rooms[roomID]))
	for connected := range h.rooms[roomID] {
		connections = append(connections, connected)
	}
	h.mu.RUnlock()
	for _, connected := range connections {
		if !connected.enqueue(value) && h.logger != nil {
			h.logger.Warn("websocket_queue_full", "room_id", roomID)
		}
	}
}

func (h *Hub) writePump(connected *client) {
	ticker := time.NewTicker(25 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case value, ok := <-connected.send:
			if !ok {
				return
			}
			if err := h.writeWebSocketValue(connected, value); err != nil {
				if h.logger != nil {
					h.logger.Warn("websocket_write_failed", "error", err)
				}
				connected.stop()
				return
			}
		case <-ticker.C:
			if h.presence != nil && connected.userID != "" {
				if err := h.presence.SetOnline(context.Background(), connected.userID, connected.id); err != nil && h.logger != nil {
					h.logger.Warn("presence_heartbeat_failed", "user_id", connected.userID, "error", err)
				}
			}
			if err := connected.conn.WriteControl(websocket.PingMessage, nil, time.Now().Add(3*time.Second)); err != nil {
				if h.logger != nil {
					h.logger.Warn("websocket_ping_failed", "error", err)
				}
				connected.stop()
				return
			}
		}
	}
}

func (h *Hub) writeWebSocketValue(connected *client, value serverMessage) error {
	if err := connected.conn.SetWriteDeadline(time.Now().Add(3 * time.Second)); err != nil {
		if h.logger != nil {
			h.logger.Warn("websocket_write_setup_failed", "error", err)
		}
		return err
	}
	return connected.conn.WriteJSON(value)
}

func (c *client) enqueue(value serverMessage) bool {
	c.stateMu.RLock()
	defer c.stateMu.RUnlock()
	if c.closed {
		return false
	}
	select {
	case c.send <- value:
		return true
	default:
		return false
	}
}

func (c *client) stop() {
	c.stateMu.Lock()
	defer c.stateMu.Unlock()
	if c.closed {
		return
	}
	c.closed = true
	close(c.send)
}
