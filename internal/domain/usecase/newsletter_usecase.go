package usecase

import (
	"context"
)

type NewsletterUsecase interface {
	Subscribe(ctx context.Context, email string) error
	Verify(ctx context.Context, token string) error
	Unsubscribe(ctx context.Context, email string) error
}
