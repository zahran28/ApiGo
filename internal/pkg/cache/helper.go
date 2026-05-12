package cache

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/redis/go-redis/v9"
)

// ClearCacheByPattern deletes all keys matching the given pattern from Redis.
// This is used for cache invalidation when data changes (e.g. search results).
func ClearCacheByPattern(ctx context.Context, rdb *redis.Client, pattern string) error {
	var cursor uint64
	var n int
	for {
		var keys []string
		var err error
		keys, cursor, err = rdb.Scan(ctx, cursor, pattern, 100).Result()
		if err != nil {
			slog.Error("Redis SCAN failed", "pattern", pattern, "error", err)
			return err
		}

		if len(keys) > 0 {
			if err := rdb.Del(ctx, keys...).Err(); err != nil {
				slog.Error("Redis DEL failed", "keys_count", len(keys), "error", err)
				return err
			}
			n += len(keys)
		}

		if cursor == 0 {
			break
		}
	}

	if n > 0 {
		slog.Info("Cache invalidated by pattern", "pattern", pattern, "keys_deleted", n)
	}
	return nil
}

// ClearProductSearchCache is a specialized helper for product search results.
func ClearProductSearchCache(ctx context.Context, rdb *redis.Client) error {
	return ClearCacheByPattern(ctx, rdb, "products:search:*")
}

// ClearProductDetailCache clears a specific product's cached detail by slug.
func ClearProductDetailCache(ctx context.Context, rdb *redis.Client, slug string) error {
	return rdb.Del(ctx, fmt.Sprintf("product:slug:%s", slug)).Err()
}
