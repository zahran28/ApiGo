package usecase

import (
	"context"
	"zaza/internal/domain/entity"
)

// ============================================================
// RESPONSE DTOs
// ============================================================

type PaginatedChatHistory struct {
	Messages []entity.ChatMessage `json:"messages"`
	Total    int                  `json:"total"`
	Page     int                  `json:"page"`
	Limit    int                  `json:"limit"`
}

// ============================================================
// USECASE INTERFACE
// ============================================================

type ChatUsecase interface {
	SendMessage(ctx context.Context, msg *entity.ChatMessage) error
	GetHistory(ctx context.Context, roomID string, page, limit int) (*PaginatedChatHistory, error)
	GetActiveRooms(ctx context.Context) ([]entity.ActiveRoom, error)
	SaveMessageAsync(msg *entity.ChatMessage)
}
