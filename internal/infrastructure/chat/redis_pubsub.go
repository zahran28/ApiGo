package chatinfra

import (
	"context"
	"encoding/json"
	"log/slog"

	"zaza/internal/domain/entity"

	"github.com/redis/go-redis/v9"
)

const (
	chatChannel = "zaza:chat:broadcast"
)

// RedisPubSub menangani komunikasi antar instance server via Redis Pub/Sub.
type RedisPubSub struct {
	rdb *redis.Client
	hub *Hub
}

// NewRedisPubSub membuat instance RedisPubSub baru.
func NewRedisPubSub(rdb *redis.Client, hub *Hub) *RedisPubSub {
	return &RedisPubSub{
		rdb: rdb,
		hub: hub,
	}
}

// Publish mengirim pesan ke Redis channel.
func (ps *RedisPubSub) Publish(ctx context.Context, msg *entity.ChatMessage) error {
	data, err := json.Marshal(msg)
	if err != nil {
		return err
	}
	return ps.rdb.Publish(ctx, chatChannel, data).Err()
}

// Subscribe mendengarkan pesan dari Redis channel dan mengirimnya ke Hub.
// Harus dijalankan sebagai goroutine.
func (ps *RedisPubSub) Subscribe(ctx context.Context) {
	pubsub := ps.rdb.Subscribe(ctx, chatChannel)
	defer pubsub.Close()

	ch := pubsub.Channel()
	slog.Info("Redis Pub/Sub subscribed to chat channel")

	for msg := range ch {
		var chatMsg entity.ChatMessage
		if err := json.Unmarshal([]byte(msg.Payload), &chatMsg); err != nil {
			slog.Warn("Redis Pub/Sub invalid JSON", "err", err)
			continue
		}

		// Kirim ke hub lokal untuk di-fan-out ke klien yang terhubung ke instance ini
		ps.hub.BroadcastFromRedis(&chatMsg)
	}
}
