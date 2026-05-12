package entity

import "time"

// ChatMessage merepresentasikan entitas pesan chat dalam sistem.
type ChatMessage struct {
	ID         int64     `json:"id,omitempty" gorm:"primaryKey"`
	Type       string    `json:"type"`        // "message" | "typing" | "read" | "system"
	RoomID     string    `json:"room_id" gorm:"index"` // "user_{user_id}"
	SenderID   int64     `json:"sender_id"`
	SenderRole string    `json:"sender_role"` // "customer" | "admin"
	Content    string    `json:"content"`
	Timestamp  time.Time `json:"timestamp"`
}

// ActiveRoom merepresentasikan entitas room chat yang sedang aktif.
type ActiveRoom struct {
	RoomID        string    `json:"room_id" gorm:"primaryKey"`
	UserID        int64     `json:"user_id" gorm:"index"`
	LastMessage   string    `json:"last_message"`
	LastMessageAt time.Time `json:"last_message_at"`
}
