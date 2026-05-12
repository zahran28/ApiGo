package postgres

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"zaza/internal/domain/entity"
	"zaza/internal/domain/repository"
)

type broadcastRepository struct {
	db *gorm.DB
}

func NewBroadcastRepository(db *gorm.DB) repository.BroadcastRepository {
	return &broadcastRepository{db: db}
}

func (r *broadcastRepository) CreateCampaign(ctx context.Context, campaign *entity.BroadcastCampaign) error {
	return r.db.WithContext(ctx).Create(campaign).Error
}

func (r *broadcastRepository) GetCampaignByID(ctx context.Context, id uuid.UUID) (*entity.BroadcastCampaign, error) {
	var campaign entity.BroadcastCampaign
	if err := r.db.WithContext(ctx).First(&campaign, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &campaign, nil
}

func (r *broadcastRepository) ListCampaigns(ctx context.Context, limit, offset int) ([]entity.BroadcastCampaign, int64, error) {
	var campaigns []entity.BroadcastCampaign
	var total int64

	// Use separate queries to avoid GORM statement pollution
	if err := r.db.WithContext(ctx).Model(&entity.BroadcastCampaign{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := r.db.WithContext(ctx).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&campaigns).Error; err != nil {
		return nil, 0, err
	}

	return campaigns, total, nil
}

func (r *broadcastRepository) UpdateCampaign(ctx context.Context, campaign *entity.BroadcastCampaign) error {
	return r.db.WithContext(ctx).Save(campaign).Error
}

func (r *broadcastRepository) UpdateCampaignStatus(ctx context.Context, id uuid.UUID, status entity.BroadcastStatus) error {
	return r.db.WithContext(ctx).Model(&entity.BroadcastCampaign{}).Where("id = ?", id).Update("status", status).Error
}

func (r *broadcastRepository) CreateRecipient(ctx context.Context, recipient *entity.BroadcastRecipient) error {
	return r.db.WithContext(ctx).Create(recipient).Error
}

func (r *broadcastRepository) CreateRecipients(ctx context.Context, recipients []entity.BroadcastRecipient) error {
	if len(recipients) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).Create(&recipients).Error
}

func (r *broadcastRepository) GetRecipientByID(ctx context.Context, id uuid.UUID) (*entity.BroadcastRecipient, error) {
	var recipient entity.BroadcastRecipient
	if err := r.db.WithContext(ctx).First(&recipient, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &recipient, nil
}

func (r *broadcastRepository) ListRecipientsByCampaign(ctx context.Context, campaignID uuid.UUID, limit, offset int) ([]entity.BroadcastRecipient, int64, error) {
	var recipients []entity.BroadcastRecipient
	var total int64

	// Separate count and find queries to ensure clean SQL generation
	baseQuery := r.db.WithContext(ctx).Model(&entity.BroadcastRecipient{}).Where("campaign_id = ?", campaignID)
	
	if err := baseQuery.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := r.db.WithContext(ctx).
		Model(&entity.BroadcastRecipient{}).
		Where("campaign_id = ?", campaignID).
		Order("sent_at DESC NULLS FIRST").
		Limit(limit).
		Offset(offset).
		Find(&recipients).Error; err != nil {
		return nil, 0, err
	}

	return recipients, total, nil
}

func (r *broadcastRepository) UpdateRecipientStatus(ctx context.Context, id uuid.UUID, status entity.RecipientStatus, errorMsg string) error {
	updates := map[string]interface{}{
		"status":        status,
		"error_message": errorMsg,
	}
	if status == entity.RecipientStatusSent {
		updates["sent_at"] = gorm.Expr("CURRENT_TIMESTAMP")
	}
	return r.db.WithContext(ctx).Model(&entity.BroadcastRecipient{}).Where("id = ?", id).Updates(updates).Error
}

func (r *broadcastRepository) GetCampaignProgress(ctx context.Context, campaignID uuid.UUID) (int, int, int, error) {
	var results []struct {
		Status entity.RecipientStatus
		Count  int
	}

	err := r.db.WithContext(ctx).Model(&entity.BroadcastRecipient{}).
		Select("status, count(*) as count").
		Where("campaign_id = ?", campaignID).
		Group("status").
		Scan(&results).Error

	if err != nil {
		return 0, 0, 0, err
	}

	var total, sent, failed int
	for _, res := range results {
		total += res.Count
		if res.Status == entity.RecipientStatusSent {
			sent = res.Count
		} else if res.Status == entity.RecipientStatusFailed {
			failed = res.Count
		}
	}

	return total, sent, failed, nil
}
