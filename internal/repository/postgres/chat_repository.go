package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"zaza/internal/domain/entity"
	"zaza/internal/domain/repository"
)

type chatRepository struct {
	db *sql.DB
}

// NewChatRepository membuat instance baru chatRepository dengan PostgreSQL.
func NewChatRepository(database *sql.DB) repository.ChatRepository {
	return &chatRepository{db: database}
}

func (r *chatRepository) SaveMessage(ctx context.Context, msg *entity.ChatMessage) error {
	query := `
		INSERT INTO chat_messages (room_id, sender_id, sender_role, msg_type, content, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id`

	err := r.db.QueryRowContext(ctx, query,
		msg.RoomID, msg.SenderID, msg.SenderRole, msg.Type, msg.Content, msg.Timestamp,
	).Scan(&msg.ID)
	if err != nil {
		return fmt.Errorf("chatRepository.SaveMessage: %w", err)
	}
	return nil
}

func (r *chatRepository) GetHistory(ctx context.Context, roomID string, page, limit int) ([]entity.ChatMessage, int, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 50
	}
	offset := (page - 1) * limit

	var total int
	countQuery := `SELECT COUNT(*) FROM chat_messages WHERE room_id = $1`
	if err := r.db.QueryRowContext(ctx, countQuery, roomID).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("chatRepository.GetHistory count: %w", err)
	}

	query := `
		SELECT id, room_id, sender_id, sender_role, msg_type, content, created_at
		FROM chat_messages
		WHERE room_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3`

	rows, err := r.db.QueryContext(ctx, query, roomID, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("chatRepository.GetHistory query: %w", err)
	}
	defer rows.Close()

	var messages []entity.ChatMessage
	for rows.Next() {
		var m entity.ChatMessage
		if err := rows.Scan(&m.ID, &m.RoomID, &m.SenderID, &m.SenderRole, &m.Type, &m.Content, &m.Timestamp); err != nil {
			return nil, 0, fmt.Errorf("chatRepository.GetHistory scan: %w", err)
		}
		messages = append(messages, m)
	}
	return messages, total, nil
}

func (r *chatRepository) GetActiveRooms(ctx context.Context) ([]entity.ActiveRoom, error) {
	query := `
		SELECT DISTINCT ON (room_id)
			room_id,
			sender_id,
			content,
			created_at
		FROM chat_messages
		WHERE sender_role = 'customer'
		ORDER BY room_id, created_at DESC`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("chatRepository.GetActiveRooms: %w", err)
	}
	defer rows.Close()

	var rooms []entity.ActiveRoom
	for rows.Next() {
		var ar entity.ActiveRoom
		var senderID int64
		if err := rows.Scan(&ar.RoomID, &senderID, &ar.LastMessage, &ar.LastMessageAt); err != nil {
			return nil, fmt.Errorf("chatRepository.GetActiveRooms scan: %w", err)
		}
		ar.UserID = senderID
		rooms = append(rooms, ar)
	}
	return rooms, nil
}
