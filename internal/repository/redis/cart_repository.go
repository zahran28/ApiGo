package redis

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"zaza/internal/domain/entity"
	"zaza/internal/domain/repository"
	"github.com/redis/go-redis/v9"
)

type cartRepository struct {
	rdb *redis.Client
}

// NewCartRepository membuat instance baru cartRepository dengan Redis.
func NewCartRepository(rdb *redis.Client) repository.CartRepository {
	return &cartRepository{rdb: rdb}
}

func (r *cartRepository) SetItem(ctx context.Context, userID string, item entity.CartItem) error {
	key := fmt.Sprintf("cart:%s", userID)
	data, err := json.Marshal(item)
	if err != nil {
		return fmt.Errorf("failed to marshal cart item: %w", err)
	}

	err = r.rdb.HSet(ctx, key, item.ProductID, data).Err()
	if err != nil {
		return fmt.Errorf("redis hset error: %w", err)
	}

	return r.rdb.Expire(ctx, key, 7*24*time.Hour).Err()
}

func (r *cartRepository) GetItems(ctx context.Context, userID string) ([]entity.CartItem, error) {
	key := fmt.Sprintf("cart:%s", userID)
	res, err := r.rdb.HGetAll(ctx, key).Result()
	if err != nil {
		return nil, fmt.Errorf("redis hgetall error: %w", err)
	}

	var items []entity.CartItem
	for _, val := range res {
		var item entity.CartItem
		if err := json.Unmarshal([]byte(val), &item); err != nil {
			continue
		}
		items = append(items, item)
	}

	// Simple sort by ProductID for consistency
	for i := 0; i < len(items)-1; i++ {
		for j := i + 1; j < len(items); j++ {
			if items[i].ProductID > items[j].ProductID {
				items[i], items[j] = items[j], items[i]
			}
		}
	}
	
	return items, nil
}

func (r *cartRepository) RemoveItem(ctx context.Context, userID string, productID string) error {
	key := fmt.Sprintf("cart:%s", userID)
	if err := r.rdb.HDel(ctx, key, productID).Err(); err != nil {
		return fmt.Errorf("redis hdel error: %w", err)
	}
	// Refresh TTL on mutation
	return r.rdb.Expire(ctx, key, 7*24*time.Hour).Err()
}

func (r *cartRepository) HasItem(ctx context.Context, userID string, productID string) (bool, error) {
	key := fmt.Sprintf("cart:%s", userID)
	return r.rdb.HExists(ctx, key, productID).Result()
}

func (r *cartRepository) IsLocked(ctx context.Context, userID string) (bool, error) {
	key := fmt.Sprintf("checkout:%s", userID)
	data, err := r.rdb.Get(ctx, key).Result()
	if err == redis.Nil {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("redis get checkout session error: %w", err)
	}

	var session struct {
		Step int `json:"step"`
	}
	if err := json.Unmarshal([]byte(data), &session); err != nil {
		return false, nil
	}

	return session.Step >= 1, nil
}

func (r *cartRepository) Clear(ctx context.Context, userID string) error {
	key := fmt.Sprintf("cart:%s", userID)
	return r.rdb.Del(ctx, key).Err()
}
