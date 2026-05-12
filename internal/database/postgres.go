package database

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"time"

	"zaza/internal/config"

	_ "github.com/lib/pq" // Driver postgres
)

// NewPostgres membuat koneksi baru ke PostgreSQL dengan connection pool yang di-tuning.
// Mengembalikan error jika koneksi gagal, agar caller bisa handle secara graceful.
func NewPostgres(cfg *config.Config) (*sql.DB, error) {
	db, err := sql.Open("postgres", cfg.DBDSN)
	if err != nil {
		return nil, fmt.Errorf("database.NewPostgres: failed to open connection: %w", err)
	}

	// Enterprise connection pool tuning
	db.SetMaxOpenConns(cfg.PostgresMaxOpenConns)
	db.SetMaxIdleConns(cfg.PostgresMaxIdleConns)
	db.SetConnMaxLifetime(5 * time.Minute)
	db.SetConnMaxIdleTime(2 * time.Minute)

	// Ping untuk validasi koneksi
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		slog.Error("PostgreSQL is unreachable, server cannot start",
			"error", err.Error(),
			// LOW-05: Do NOT log DSN — it may contain the password.
		)
		return nil, fmt.Errorf("database.NewPostgres: failed to ping postgres: %w", err)
	}

	slog.Info("PostgreSQL connected successfully")

	return db, nil
}
