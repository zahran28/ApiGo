package usecase

import (
	"context"

	"github.com/google/uuid"
	"zaza/internal/domain/entity"
)

type CreateTemplateRequest struct {
	Name        string `json:"name" validate:"required"`
	Description string `json:"description"`
	HTMLContent string `json:"html_content" validate:"required"`
}

type UpdateTemplateRequest struct {
	Name        string `json:"name" validate:"required"`
	Description string `json:"description"`
	HTMLContent string `json:"html_content" validate:"required"`
}

type BroadcastTemplateUsecase interface {
	CreateTemplate(ctx context.Context, userID int64, req *CreateTemplateRequest) (*entity.BroadcastTemplate, error)
	GetTemplate(ctx context.Context, id uuid.UUID) (*entity.BroadcastTemplate, error)
	ListTemplates(ctx context.Context, limit, page int) ([]entity.BroadcastTemplate, int64, error)
	UpdateTemplate(ctx context.Context, id uuid.UUID, req *UpdateTemplateRequest) (*entity.BroadcastTemplate, error)
	DeleteTemplate(ctx context.Context, id uuid.UUID) error
}
