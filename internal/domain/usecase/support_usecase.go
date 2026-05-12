package usecase

import (
	"context"
	"zaza/internal/domain/entity"
)

type SupportUsecase interface {
	SubmitMessage(ctx context.Context, msg *entity.SupportMessage) error
	GetAllMessages(ctx context.Context, page, limit int, status string) ([]entity.SupportMessage, int64, error)
	ResolveMessage(ctx context.Context, id int64) error
	ReplyMessage(ctx context.Context, id int64, reply string) error
	ClaimMessage(ctx context.Context, id int64, staffID int64) error
	UnclaimMessage(ctx context.Context, id int64) error
	MarkReplied(ctx context.Context, id int64, method string) error
	UpdateInternalNotes(ctx context.Context, id int64, notes string) error
}
