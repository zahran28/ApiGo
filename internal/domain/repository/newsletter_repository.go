package repository

import (
	"context"
	"zaza/internal/domain/entity"
)

type NewsletterRepository interface {
	Subscribe(ctx context.Context, sub *entity.NewsletterSubscriber) error
	FindByEmail(ctx context.Context, email string) (*entity.NewsletterSubscriber, error)
	FindByToken(ctx context.Context, token string) (*entity.NewsletterSubscriber, error)
	Update(ctx context.Context, sub *entity.NewsletterSubscriber) error
	// Delete removed permanently if needed, usually we just set IsActive = false
	Unsubscribe(ctx context.Context, email string) error
	FindAllActive(ctx context.Context) ([]entity.NewsletterSubscriber, error)
}
