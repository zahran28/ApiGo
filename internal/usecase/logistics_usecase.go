package usecase

import (
	"context"

	"zaza/internal/domain/usecase"
	"zaza/internal/pkg/logistics"
)

type logisticsUsecase struct {
	gateway logistics.Gateway
}

func NewLogisticsUsecase(gateway logistics.Gateway) usecase.LogisticsUsecase {
	return &logisticsUsecase{
		gateway: gateway,
	}
}

func (u *logisticsUsecase) SearchAreas(ctx context.Context, keyword string, countries ...string) ([]logistics.Area, error) {
	if keyword == "" {
		return []logistics.Area{}, nil
	}
	return u.gateway.SearchAreas(ctx, keyword, countries...)
}

func (u *logisticsUsecase) GetRates(ctx context.Context, req logistics.RateRequest) ([]logistics.RateResponse, error) {
	// Add business validation if needed (e.g. valid destination string length)
	
	// Delegate to logistics gateway (e.g. Biteship)
	rates, err := u.gateway.GetRates(ctx, req)
	if err != nil {
		return nil, err
	}
	return rates, nil
}
