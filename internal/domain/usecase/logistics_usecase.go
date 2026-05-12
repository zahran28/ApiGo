package usecase

import (
	"context"

	"zaza/internal/pkg/logistics"
)

type LogisticsUsecase interface {
	SearchAreas(ctx context.Context, keyword string, countries ...string) ([]logistics.Area, error)
	GetRates(ctx context.Context, req logistics.RateRequest) ([]logistics.RateResponse, error)
	// CreateOrder, TrackPackage, GetWaybill will be added here
}
