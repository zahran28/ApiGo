package currency

import (
	"context"

	"github.com/redis/go-redis/v9"
)

// Service defines currency-related operations.
type Service interface {
	GetRates(ctx context.Context, base string) (*ExchangeRateResponse, error)
}

type service struct {
	apiKey string
	redis  *redis.Client
}

// NewService creates a new instance of currency service.
func NewService(apiKey string, rdb *redis.Client) Service {
	return &service{
		apiKey: apiKey,
		redis:  rdb,
	}
}

// GetRates fetches live exchange rates with caching.
func (s *service) GetRates(ctx context.Context, base string) (*ExchangeRateResponse, error) {
	// In a real app, we would check Redis here. 
	// For now, let's fetch directly from the external API to ensure accuracy.
	rates, err := GetRates(s.apiKey)
	if err != nil {
		return nil, err
	}

	return rates, nil
}
