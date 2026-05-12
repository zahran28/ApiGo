package entity

import (
	"time"

	"github.com/google/uuid"
)

// Player merepresentasikan entitas pemain (misal: squad bola).
type Player struct {
	ID          uuid.UUID `json:"id" gorm:"primaryKey;type:uuid;default:uuid_generate_v4()"`
	Name        string    `json:"name"`
	Position    string    `json:"position"`
	SquadNumber int       `json:"squad_number"`
	PhotoURL    string    `json:"photo_url"`
	Slug        string    `json:"slug" gorm:"uniqueIndex"`
	IsActive    bool      `json:"is_active" gorm:"default:true"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}
