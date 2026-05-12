package chat_test

import (
	"encoding/json"
	"testing"
	"time"

	"zaza/internal/module/chat"
)

// ============================================================
// HUB UNIT TESTS
// Menguji logika Hub tanpa koneksi WebSocket nyata.
// ============================================================

// mockOnMessage digunakan untuk menangkap pesan yang di-broadcast.
type capturedMsg struct {
	msg *chat.ChatMessage
}

func TestHub_RegisterClient(t *testing.T) {
	hub := chat.NewHub(nil)
	go hub.Run()
	time.Sleep(10 * time.Millisecond) // beri waktu goroutine start

	client := chat.NewTestClient(hub, "user_1", 1, "customer")
	hub.RegisterTestClient(client)
	time.Sleep(20 * time.Millisecond)

	if hub.ActiveClientCount() != 1 {
		t.Errorf("expected 1 active client, got %d", hub.ActiveClientCount())
	}
	if hub.ActiveRoomCount() != 1 {
		t.Errorf("expected 1 active room, got %d", hub.ActiveRoomCount())
	}
}

func TestHub_UnregisterClient(t *testing.T) {
	hub := chat.NewHub(nil)
	go hub.Run()
	time.Sleep(10 * time.Millisecond)

	client := chat.NewTestClient(hub, "user_2", 2, "customer")
	hub.RegisterTestClient(client)
	time.Sleep(20 * time.Millisecond)

	hub.UnregisterTestClient(client)
	time.Sleep(20 * time.Millisecond)

	if hub.ActiveClientCount() != 0 {
		t.Errorf("expected 0 active clients after unregister, got %d", hub.ActiveClientCount())
	}
	if hub.ActiveRoomCount() != 0 {
		t.Errorf("expected 0 active rooms after unregister, got %d", hub.ActiveRoomCount())
	}
}

func TestHub_BroadcastToRoom(t *testing.T) {
	var received []byte

	hub := chat.NewHub(func(msg *chat.ChatMessage) {
		data, _ := json.Marshal(msg)
		received = data
	})
	go hub.Run()
	time.Sleep(10 * time.Millisecond)

	// Client 1 di room "user_3"
	c1 := chat.NewTestClient(hub, "user_3", 3, "customer")
	// Client 2 di room berbeda "user_4" (tidak boleh terima pesan room "user_3")
	c2 := chat.NewTestClient(hub, "user_4", 4, "customer")

	hub.RegisterTestClient(c1)
	hub.RegisterTestClient(c2)
	time.Sleep(20 * time.Millisecond)

	msg := &chat.ChatMessage{
		Type:       "message",
		RoomID:     "user_3",
		SenderID:   3,
		SenderRole: "customer",
		Content:    "Hello admin!",
		Timestamp:  time.Now(),
	}
	hub.Broadcast(msg)
	time.Sleep(50 * time.Millisecond)

	// c1 harus menerima pesan
	select {
	case data := <-c1.SendCh():
		var decoded chat.ChatMessage
		if err := json.Unmarshal(data, &decoded); err != nil {
			t.Fatalf("failed to unmarshal broadcast: %v", err)
		}
		if decoded.Content != "Hello admin!" {
			t.Errorf("expected content 'Hello admin!', got %q", decoded.Content)
		}
	case <-time.After(200 * time.Millisecond):
		t.Error("c1 did not receive broadcast within timeout")
	}

	// c2 TIDAK boleh menerima pesan (berbeda room)
	select {
	case <-c2.SendCh():
		t.Error("c2 should NOT receive a message from a different room")
	case <-time.After(100 * time.Millisecond):
		// expected: no message received
	}

	// onMessage callback harus dipanggil
	time.Sleep(50 * time.Millisecond)
	if received == nil {
		t.Error("expected onMessage callback to be called")
	}
}

func TestHub_ActiveCounts(t *testing.T) {
	hub := chat.NewHub(nil)
	go hub.Run()
	time.Sleep(10 * time.Millisecond)

	c1 := chat.NewTestClient(hub, "user_5", 5, "customer")
	c2 := chat.NewTestClient(hub, "user_5", 99, "admin") // Admin di room yang sama
	c3 := chat.NewTestClient(hub, "user_6", 6, "customer")

	hub.RegisterTestClient(c1)
	hub.RegisterTestClient(c2)
	hub.RegisterTestClient(c3)
	time.Sleep(30 * time.Millisecond)

	if hub.ActiveClientCount() != 3 {
		t.Errorf("expected 3 clients, got %d", hub.ActiveClientCount())
	}
	if hub.ActiveRoomCount() != 2 {
		t.Errorf("expected 2 rooms, got %d", hub.ActiveRoomCount())
	}
}
