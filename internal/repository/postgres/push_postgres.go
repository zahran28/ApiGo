package postgres

import (
	"context"
	"zaza/internal/domain/entity"
	"zaza/internal/domain/repository"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type pushRepository struct {
	db *gorm.DB
}

func NewPushRepository(db *gorm.DB) repository.PushRepository {
	return &pushRepository{db: db}
}

func (r *pushRepository) Subscribe(ctx context.Context, sub *entity.PushSubscription) error {
	// Upsert: if endpoint already exists, update userID and keys
	return r.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "endpoint"}},
		DoUpdates: clause.AssignmentColumns([]string{"user_id", "p256dh", "auth", "updated_at"}),
	}).Create(sub).Error
}

func (r *pushRepository) Unsubscribe(ctx context.Context, endpoint string) error {
	return r.db.WithContext(ctx).Delete(&entity.PushSubscription{}, "endpoint = ?", endpoint).Error
}

func (r *pushRepository) GetByUserID(ctx context.Context, userID int64) ([]entity.PushSubscription, error) {
	var subs []entity.PushSubscription
	err := r.db.WithContext(ctx).Where("user_id = ?", userID).Find(&subs).Error
	return subs, err
}

func (r *pushRepository) DeleteByEndpoint(ctx context.Context, endpoint string) error {
	return r.db.WithContext(ctx).Delete(&entity.PushSubscription{}, "endpoint = ?", endpoint).Error
}
