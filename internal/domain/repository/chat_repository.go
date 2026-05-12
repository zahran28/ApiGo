package repository

import (
	"context"
	"zaza/internal/domain/entity"
)

// ChatRepository menyediakan kontrak akses data untuk pesan chat dan ruangan aktif.
type ChatRepository interface {
	SaveMessage(ctx context.Context, msg *entity.ChatMessage) error
	GetHistory(ctx context.Context, roomID string, page, limit int) ([]entity.ChatMessage, int, error)
	GetActiveRooms(ctx context.Context) ([]entity.ActiveRoom, error)
}
