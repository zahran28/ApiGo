package repository

import (
	"context"
	"zaza/internal/domain/entity"
)

type SupportRepository interface {
	Create(ctx context.Context, msg *entity.SupportMessage) error
	FindAll(ctx context.Context, page, limit int, status string) ([]entity.SupportMessage, int64, error)
	FindByID(ctx context.Context, id int64) (*entity.SupportMessage, error)
	UpdateStatus(ctx context.Context, id int64, status string) error
	Claim(ctx context.Context, id int64, staffID int64) error
	Unclaim(ctx context.Context, id int64) error
	MarkReplied(ctx context.Context, id int64, method string) error
	UpdateInternalNotes(ctx context.Context, id int64, notes string) error
}
