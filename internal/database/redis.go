package database

import (
	"context"
	"log/slog"
	"time"

	"zaza/internal/config"

	"github.com/redis/go-redis/v9"
)

// NewRedis membuat koneksi baru ke Redis dengan pool yang di-tuning untuk high traffic.
func NewRedis(cfg *config.Config) *redis.Client {
	rdb := redis.NewClient(&redis.Options{
		Addr:     cfg.RedisURL,
		Password: cfg.RedisPassword, // MED-09: Load from REDIS_PASSWORD env var
		DB:       0,

		// Enterprise connection pool tuning
		PoolSize:     100,
		MinIdleConns: 10,
		MaxRetries:   3,
		DialTimeout:  5 * time.Second,
		ReadTimeout:  3 * time.Second,
		WriteTimeout: 3 * time.Second,
		PoolTimeout:  4 * time.Second,
	})

	// Cek koneksi dengan timeout singkat
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if _, err := rdb.Ping(ctx).Result(); err != nil {
		slog.Warn("Redis is unreachable, server will continue without cache/cart features",
			"address", cfg.RedisURL,
			"error", err.Error(),
		)
	} else {
		slog.Info("Redis connected successfully", "address", cfg.RedisURL)
	}

	return rdb
}
