package usecase

import (
	"context"

	"github.com/google/uuid"
	"zaza/internal/domain/entity"
)

type CreateBroadcastRequest struct {
	Title          string                `json:"title" validate:"required"`
	Message        string                `json:"message" validate:"required_without=TemplateID"`
	Type           entity.BroadcastType  `json:"type" validate:"required"`
	TargetAudience entity.TargetAudience `json:"target_audience" validate:"required"`
	SegmentFilter  map[string]interface{} `json:"segment_filter"`
	TemplateID     *uuid.UUID            `json:"template_id"`
	IsHTML         bool                  `json:"is_html"`
}

type BroadcastUsecase interface {
	CreateAndSend(ctx context.Context, userID int64, req *CreateBroadcastRequest) (*entity.BroadcastCampaign, error)
	GetBroadcast(ctx context.Context, id uuid.UUID) (*entity.BroadcastCampaign, error)
	ListBroadcasts(ctx context.Context, limit, page int) ([]entity.BroadcastCampaign, int64, error)
	GetRecipients(ctx context.Context, id uuid.UUID, limit, page int) ([]entity.BroadcastRecipient, int64, error)
}
