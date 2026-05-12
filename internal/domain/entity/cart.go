package entity

import (
	"encoding/json"
	"time"
)

// CartItem merepresentasikan item di dalam keranjang belanja.
type CartItem struct {
	ProductID string    `json:"product_id"`
	Name      string    `json:"name"` // Alias for ProductName to match usecase
	Quantity  int       `json:"quantity"`
	Price     float64   `json:"price"`
	Size      string    `json:"size"`
	Weight    float64   `json:"weight"`
	Stock     int       `json:"stock"` // Live stock cache
	Attributes json.RawMessage `json:"attributes,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Cart merepresentasikan keranjang belanja milik user atau guest.
type Cart struct {
	ID        string     `json:"id"` // Bisa berupa userID atau sessionID
	Items     []CartItem `json:"items"`
	UpdatedAt time.Time  `json:"updated_at"`
}
