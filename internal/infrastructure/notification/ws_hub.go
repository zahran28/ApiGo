package notification

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

const (
	wsWriteWait  = 10 * time.Second
	wsPongWait   = 60 * time.Second
	wsPingPeriod = (wsPongWait * 9) / 10
)

var wsUpgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	// Allow all origins in dev; restrict in prod via config.
	CheckOrigin: func(r *http.Request) bool { return true },
}

// wsClient represents one user's WebSocket connection waiting for notifications.
type wsClient struct {
	userID int64
	conn   *websocket.Conn
	send   chan []byte
	hub    *WSHub
}

// WSHub manages active WebSocket connections keyed by userID.
type WSHub struct {
	clients map[int64][]*wsClient
	mu      sync.RWMutex
}

// NewWSHub creates a new WebSocket notification hub.
func NewWSHub() *WSHub {
	return &WSHub{
		clients: make(map[int64][]*wsClient),
	}
}

// register adds a client.
func (h *WSHub) register(c *wsClient) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.clients[c.userID] = append(h.clients[c.userID], c)
	slog.Info("Notification WS client connected", "user_id", c.userID)
}

// unregister removes a client and closes its send channel.
func (h *WSHub) unregister(c *wsClient) {
	h.mu.Lock()
	defer h.mu.Unlock()
	list := h.clients[c.userID]
	for i, cl := range list {
		if cl == c {
			h.clients[c.userID] = append(list[:i], list[i+1:]...)
			close(c.send)
			break
		}
	}
	if len(h.clients[c.userID]) == 0 {
		delete(h.clients, c.userID)
	}
	slog.Info("Notification WS client disconnected", "user_id", c.userID)
}

// BroadcastToUser sends an SSEEvent (json) to all open WS connections of a user.
func (h *WSHub) BroadcastToUser(userID int64, event SSEEvent) {
	data, err := json.Marshal(event)
	if err != nil {
		return
	}

	h.mu.RLock()
	list := h.clients[userID]
	h.mu.RUnlock()

	for _, c := range list {
		select {
		case c.send <- data:
		default:
			// Slow client — drop rather than block.
		}
	}
}

// ServeWS upgrades the HTTP connection to WebSocket for the given authenticated userID.
// Call this from your HTTP handler after validating the JWT.
func (h *WSHub) ServeWS(w http.ResponseWriter, r *http.Request, userID int64) {
	conn, err := wsUpgrader.Upgrade(w, r, nil)
	if err != nil {
		slog.Warn("Notification WS upgrade failed", "user_id", userID, "err", err)
		return
	}

	c := &wsClient{
		userID: userID,
		conn:   conn,
		send:   make(chan []byte, 64),
		hub:    h,
	}
	h.register(c)

	go c.writePump()
	c.readPump() // blocks until disconnect
}

// readPump keeps the connection alive by consuming pong/pings.
// Notifications are server-push only, so we ignore any data from the client.
func (c *wsClient) readPump() {
	defer func() {
		c.hub.unregister(c)
		c.conn.Close()
	}()

	c.conn.SetReadLimit(512)
	c.conn.SetReadDeadline(time.Now().Add(wsPongWait))
	c.conn.SetPongHandler(func(string) error {
		c.conn.SetReadDeadline(time.Now().Add(wsPongWait))
		return nil
	})

	for {
		// We don't process incoming messages; just drain to handle control frames.
		if _, _, err := c.conn.ReadMessage(); err != nil {
			break
		}
	}
}

// writePump flushes queued messages and sends periodic pings.
func (c *wsClient) writePump() {
	ticker := time.NewTicker(wsPingPeriod)
	defer func() {
		ticker.Stop()
		c.conn.Close()
	}()

	for {
		select {
		case msg, ok := <-c.send:
			c.conn.SetWriteDeadline(time.Now().Add(wsWriteWait))
			if !ok {
				c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			if err := c.conn.WriteMessage(websocket.TextMessage, msg); err != nil {
				return
			}

		case <-ticker.C:
			c.conn.SetWriteDeadline(time.Now().Add(wsWriteWait))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}
