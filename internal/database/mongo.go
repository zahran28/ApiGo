package database

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// NewMongo membuat koneksi baru ke MongoDB.
// Mengembalikan error jika koneksi gagal, agar caller bisa handle secara graceful.
func NewMongo(uri string) (*mongo.Client, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	client, err := mongo.Connect(ctx, options.Client().ApplyURI(uri))
	if err != nil {
		return nil, fmt.Errorf("database.NewMongo: failed to connect: %w", err)
	}

	// Ping untuk memastikan koneksi benar-benar aktif
	if err := client.Ping(ctx, nil); err != nil {
		return nil, fmt.Errorf("database.NewMongo: ping failed: %w", err)
	}

	slog.Info("MongoDB connected successfully")
	return client, nil
}
