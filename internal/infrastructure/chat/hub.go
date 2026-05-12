package chatinfra

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"zaza/internal/domain/entity"

	"github.com/gorilla/websocket"
)

const (
	writeWait      = 10 * time.Second
	pongWait       = 60 * time.Second
	pingPeriod     = (pongWait * 9) / 10
	maxMessageSize = 4096
)

// Client merepresentasikan satu koneksi WebSocket yang terhubung ke Hub.
type Client struct {
	Hub      *Hub
	Conn     *websocket.Conn
	Send     chan []byte
	RoomID   string
	UserID   int64
	UserRole string // "customer" | "admin"
}

// Hub mengelola semua koneksi WebSocket yang aktif.
// Menggunakan channel untuk thread-safety tanpa mutex di hot-path.
type Hub struct {
	// clients: semua klien yang aktif, dikelompokkan per room_id
	rooms      map[string]map[*Client]bool
	Register   chan *Client
	Unregister chan *Client
	BroadcastChan  chan *entity.ChatMessage
	mu         sync.RWMutex

	// onMessage dipanggil saat ada pesan baru (untuk async persist + Redis publish)
	onMessage func(msg *entity.ChatMessage)
}

// SetOnMessage mengatur callback onMessage
func (h *Hub) SetOnMessage(onMessage func(msg *entity.ChatMessage)) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.onMessage = onMessage
}

// NewHub membuat instance Hub baru.
func NewHub(onMessage func(msg *entity.ChatMessage)) *Hub {
	return &Hub{
		rooms:      make(map[string]map[*Client]bool),
		Register:   make(chan *Client, 64),
		Unregister: make(chan *Client, 64),
		BroadcastChan:  make(chan *entity.ChatMessage, 256),
		onMessage:  onMessage,
	}
}

// Run adalah event loop utama Hub. Harus dijalankan sebagai goroutine.
// Menangani register, unregister, dan broadcast secara serial untuk thread-safety.
func (h *Hub) Run() {
	for {
		select {
		case client := <-h.Register:
			h.mu.Lock()
			if h.rooms[client.RoomID] == nil {
				h.rooms[client.RoomID] = make(map[*Client]bool)
			}
			h.rooms[client.RoomID][client] = true
			h.mu.Unlock()
			slog.Info("WebSocket client connected",
				"room_id", client.RoomID,
				"user_id", client.UserID,
				"role", client.UserRole,
			)

		case client := <-h.Unregister:
			h.mu.Lock()
			if clients, ok := h.rooms[client.RoomID]; ok {
				if _, ok := clients[client]; ok {
					delete(clients, client)
					close(client.Send)
					if len(clients) == 0 {
						delete(h.rooms, client.RoomID)
					}
				}
			}
			h.mu.Unlock()
			slog.Info("WebSocket client disconnected",
				"room_id", client.RoomID,
				"user_id", client.UserID,
			)

		case msg := <-h.BroadcastChan:
			// TIDAK melakukan fan-out lokal di sini untuk menghindari pesan ganda.
			// Langsung lewatkan ke onMessage untuk di-publish ke Redis.
			// Redis subscriber akan menerima dan memanggil BroadcastFromRedis 
			// yang melakukan fan-out sesungguhnya ke seluruh instance/lokal klien.

			// Callback async untuk persist + Redis publish
			h.mu.RLock()
			onMsg := h.onMessage
			h.mu.RUnlock()
			if onMsg != nil {
				go onMsg(msg)
			}
		}
	}
}

// Broadcast mengirim pesan ke semua client di room tertentu.
func (h *Hub) Broadcast(msg *entity.ChatMessage) {
	h.BroadcastChan <- msg
}

// BroadcastFromRedis mengirim pesan yang datang dari Redis Pub/Sub ke local clients.
// Tidak memanggil onMessage untuk menghindari loop.
func (h *Hub) BroadcastFromRedis(msg *entity.ChatMessage) {
	h.mu.RLock()
	clients := h.rooms[msg.RoomID]
	h.mu.RUnlock()

	data, err := json.Marshal(msg)
	if err != nil {
		return
	}

	for client := range clients {
		select {
		case client.Send <- data:
		default:
			h.Unregister <- client
		}
	}
}

// ActiveRoomCount mengembalikan jumlah room yang aktif (untuk metrics).
func (h *Hub) ActiveRoomCount() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.rooms)
}

// ActiveClientCount mengembalikan total koneksi aktif.
func (h *Hub) ActiveClientCount() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	total := 0
	for _, clients := range h.rooms {
		total += len(clients)
	}
	return total
}

// ============================================================
// CLIENT READ/WRITE PUMPS
// ============================================================

// ReadPump memproses pesan dari WebSocket dan mengirimnya ke Hub untuk di-broadcast.
func (c *Client) ReadPump() {
	defer func() {
		c.Hub.Unregister <- c
		c.Conn.Close()
	}()

	c.Conn.SetReadLimit(maxMessageSize)
	c.Conn.SetReadDeadline(time.Now().Add(pongWait))
	c.Conn.SetPongHandler(func(string) error {
		c.Conn.SetReadDeadline(time.Now().Add(pongWait))
		return nil
	})

	for {
		_, rawMsg, err := c.Conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				slog.Warn("WebSocket read error", "user_id", c.UserID, "err", err)
			}
			break
		}

		var msg entity.ChatMessage
		if err := json.Unmarshal(rawMsg, &msg); err != nil {
			slog.Warn("WebSocket invalid JSON from client", "user_id", c.UserID, "err", err)
			continue
		}

		// Override dengan data server-side (tidak boleh klien memalsukan identitasnya)
		msg.RoomID = c.RoomID
		msg.SenderID = c.UserID
		msg.SenderRole = c.UserRole
		msg.Timestamp = time.Now()

		if msg.Type == "" {
			msg.Type = "message"
		}

		c.Hub.Broadcast(&msg)
	}
}

// WritePump mengirim pesan dari channel ke koneksi WebSocket.
func (c *Client) WritePump() {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		c.Conn.Close()
	}()

	for {
		select {
		case message, ok := <-c.Send:
			c.Conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				c.Conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			w, err := c.Conn.NextWriter(websocket.TextMessage)
			if err != nil {
				return
			}
			w.Write(message)
			// Flush queued messages dalam satu write cycle
			n := len(c.Send)
			for i := 0; i < n; i++ {
				w.Write([]byte("\n"))
				w.Write(<-c.Send)
			}
			if err := w.Close(); err != nil {
				return
			}

		case <-ticker.C:
			c.Conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.Conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

// SystemMessage mengirim pesan sistem ke satu klien (misalnya setelah connect).
func (c *Client) SystemMessage(content string) {
	msg := &entity.ChatMessage{
		Type:      "system",
		RoomID:    c.RoomID,
		SenderID:  0,
		Content:   content,
		Timestamp: time.Now(),
	}
	data, _ := json.Marshal(msg)
	select {
	case c.Send <- data:
	default:
	}
}

// BuildRoomID builder helper
func BuildRoomID(userID int64) string {
	return fmt.Sprintf("user_%d", userID)
}
