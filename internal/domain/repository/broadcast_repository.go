package repository

import (
	"context"

	"github.com/google/uuid"
	"zaza/internal/domain/entity"
)

type BroadcastRepository interface {
	CreateCampaign(ctx context.Context, campaign *entity.BroadcastCampaign) error
	GetCampaignByID(ctx context.Context, id uuid.UUID) (*entity.BroadcastCampaign, error)
	ListCampaigns(ctx context.Context, limit, offset int) ([]entity.BroadcastCampaign, int64, error)
	UpdateCampaign(ctx context.Context, campaign *entity.BroadcastCampaign) error
	UpdateCampaignStatus(ctx context.Context, id uuid.UUID, status entity.BroadcastStatus) error

	CreateRecipient(ctx context.Context, recipient *entity.BroadcastRecipient) error
	CreateRecipients(ctx context.Context, recipients []entity.BroadcastRecipient) error
	GetRecipientByID(ctx context.Context, id uuid.UUID) (*entity.BroadcastRecipient, error)
	ListRecipientsByCampaign(ctx context.Context, campaignID uuid.UUID, limit, offset int) ([]entity.BroadcastRecipient, int64, error)
	UpdateRecipientStatus(ctx context.Context, id uuid.UUID, status entity.RecipientStatus, errorMsg string) error
	
	// Stats
	GetCampaignProgress(ctx context.Context, campaignID uuid.UUID) (int, int, int, error)
}
