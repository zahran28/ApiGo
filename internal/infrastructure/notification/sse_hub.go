package notification

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
)

// SSEEvent represents the data sent to the client.
type SSEEvent struct {
	Type    string      `json:"type"`
	Payload interface{} `json:"payload"`
}

// Hub manages active SSE connections.
type Hub struct {
	// Map of user_id -> channel for sending events
	clients map[int64][]chan SSEEvent
	mu      sync.RWMutex
}

// NewHub creates a new SSE Hub for notifications.
func NewHub() *Hub {
	return &Hub{
		clients: make(map[int64][]chan SSEEvent),
	}
}

// Register adds a new client channel for a user.
func (h *Hub) Register(userID int64) chan SSEEvent {
	h.mu.Lock()
	defer h.mu.Unlock()

	ch := make(chan SSEEvent, 10)
	h.clients[userID] = append(h.clients[userID], ch)
	return ch
}

// Unregister removes a client channel.
func (h *Hub) Unregister(userID int64, ch chan SSEEvent) {
	h.mu.Lock()
	defer h.mu.Unlock()

	channels := h.clients[userID]
	for i, c := range channels {
		if c == ch {
			h.clients[userID] = append(channels[:i], channels[i+1:]...)
			close(ch)
			break
		}
	}
	if len(h.clients[userID]) == 0 {
		delete(h.clients, userID)
	}
}

// Broadcast sends an event to all active connections of a user.
func (h *Hub) Broadcast(userID int64, event SSEEvent) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	channels, ok := h.clients[userID]
	if !ok {
		return
	}

	for _, ch := range channels {
		select {
		case ch <- event:
		default:
			// Buffer full, skip or handle
		}
	}
}

// ServeHTTP implements the SSE connection handler.
func (h *Hub) ServeHTTP(w http.ResponseWriter, r *http.Request, userID int64) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "Streaming unsupported", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	ch := h.Register(userID)
	defer h.Unregister(userID, ch)

	// Send initial "connected" event
	fmt.Fprintf(w, "event: connected\ndata: {\"status\":\"ok\"}\n\n")
	flusher.Flush()

	notify := r.Context().Done()

	for {
		select {
		case <-notify:
			return
		case event := <-ch:
			data, _ := json.Marshal(event)
			fmt.Fprintf(w, "event: %s\ndata: %s\n\n", event.Type, string(data))
			flusher.Flush()
		}
	}
}
