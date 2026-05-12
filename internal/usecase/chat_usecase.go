package usecase

import (
	"context"
	"log/slog"
	"time"

	"zaza/internal/domain/entity"
	"zaza/internal/domain/repository"
	"zaza/internal/domain/usecase"
	chatinfra "zaza/internal/infrastructure/chat"
	"zaza/internal/pkg/apperror"
)

type chatUsecase struct {
	repo   repository.ChatRepository
	pubsub *chatinfra.RedisPubSub
}

// NewChatUsecase membuat instance baru chatUsecase.
func NewChatUsecase(repo repository.ChatRepository, pubsub *chatinfra.RedisPubSub) usecase.ChatUsecase {
	return &chatUsecase{repo: repo, pubsub: pubsub}
}

func (u *chatUsecase) SendMessage(ctx context.Context, msg *entity.ChatMessage) error {
	// Publish ke Redis agar instance lain menerima pesan ini
	if err := u.pubsub.Publish(ctx, msg); err != nil {
		slog.Error("chatUsecase: failed to publish to Redis", "err", err)
	}

	// Persist ke database (hanya pesan teks, bukan typing indicator)
	if msg.Type == "message" {
		if err := u.repo.SaveMessage(ctx, msg); err != nil {
			slog.Error("chatUsecase: failed to save message to DB", "err", err)
			return apperror.WithMessage(apperror.ErrInternalServer, "gagal menyimpan pesan chat")
		}
	}
	return nil
}

func (u *chatUsecase) GetHistory(ctx context.Context, roomID string, page, limit int) (*usecase.PaginatedChatHistory, error) {
	messages, total, err := u.repo.GetHistory(ctx, roomID, page, limit)
	if err != nil {
		return nil, apperror.WithMessage(apperror.ErrInternalServer, "gagal mengambil riwayat chat")
	}
	return &usecase.PaginatedChatHistory{
		Messages: messages,
		Total:    total,
		Page:     page,
		Limit:    limit,
	}, nil
}

func (u *chatUsecase) GetActiveRooms(ctx context.Context) ([]entity.ActiveRoom, error) {
	rooms, err := u.repo.GetActiveRooms(ctx)
	if err != nil {
		return nil, apperror.WithMessage(apperror.ErrInternalServer, "gagal mengambil daftar room aktif")
	}
	return rooms, nil
}

func (u *chatUsecase) SaveMessageAsync(msg *entity.ChatMessage) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Persist ke database
	if msg.Type == "message" {
		if err := u.repo.SaveMessage(ctx, msg); err != nil {
			slog.Error("chatUsecase: failed to save message to DB async", "err", err)
		}
	}

	// Publish ke Redis
	if err := u.pubsub.Publish(ctx, msg); err != nil {
		slog.Error("chatUsecase: failed to publish to Redis async", "err", err)
	}
}
