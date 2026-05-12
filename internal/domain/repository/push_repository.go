package repository

import (
	"context"
	"zaza/internal/domain/entity"
)

type PushRepository interface {
	Subscribe(ctx context.Context, sub *entity.PushSubscription) error
	Unsubscribe(ctx context.Context, endpoint string) error
	GetByUserID(ctx context.Context, userID int64) ([]entity.PushSubscription, error)
	DeleteByEndpoint(ctx context.Context, endpoint string) error
}
