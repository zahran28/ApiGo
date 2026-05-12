package postgres

import (
	"context"
	"gorm.io/gorm"
	"zaza/internal/domain/entity"
	"zaza/internal/domain/repository"
)

type newsletterRepository struct {
	db *gorm.DB
}

func NewNewsletterRepository(db *gorm.DB) repository.NewsletterRepository {
	return &newsletterRepository{db: db}
}

func (r *newsletterRepository) Subscribe(ctx context.Context, sub *entity.NewsletterSubscriber) error {
	return r.db.WithContext(ctx).Create(sub).Error
}

func (r *newsletterRepository) FindByEmail(ctx context.Context, email string) (*entity.NewsletterSubscriber, error) {
	var sub entity.NewsletterSubscriber
	err := r.db.WithContext(ctx).Where("email = ?", email).First(&sub).Error
	if err != nil {
		return nil, err
	}
	return &sub, nil
}

func (r *newsletterRepository) FindByToken(ctx context.Context, token string) (*entity.NewsletterSubscriber, error) {
	var sub entity.NewsletterSubscriber
	err := r.db.WithContext(ctx).Where("verification_token = ?", token).First(&sub).Error
	if err != nil {
		return nil, err
	}
	return &sub, nil
}

func (r *newsletterRepository) Update(ctx context.Context, sub *entity.NewsletterSubscriber) error {
	return r.db.WithContext(ctx).Save(sub).Error
}

func (r *newsletterRepository) Unsubscribe(ctx context.Context, email string) error {
	return r.db.WithContext(ctx).Model(&entity.NewsletterSubscriber{}).
		Where("email = ?", email).
		Update("is_active", false).Error
}

func (r *newsletterRepository) FindAllActive(ctx context.Context) ([]entity.NewsletterSubscriber, error) {
	var subs []entity.NewsletterSubscriber
	err := r.db.WithContext(ctx).Where("is_active = ?", true).Find(&subs).Error
	return subs, err
}
