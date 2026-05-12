package main

import (
	"log"
	"zaza/internal/config"
	"zaza/internal/database"
)

func main() {
	cfg := config.Load()
	sqlDB, err := database.NewPostgres(cfg)
	if err != nil {
		log.Fatal(err)
	}

	queries := []string{
		"ALTER TABLE support_messages ADD COLUMN IF NOT EXISTS claimed_by BIGINT REFERENCES users(id) ON DELETE SET NULL;",
		"ALTER TABLE support_messages ADD COLUMN IF NOT EXISTS claimed_at TIMESTAMP WITH TIME ZONE;",
		"ALTER TABLE support_messages ADD COLUMN IF NOT EXISTS replied_via_email BOOLEAN NOT NULL DEFAULT FALSE;",
		"ALTER TABLE support_messages ADD COLUMN IF NOT EXISTS replied_via_wa BOOLEAN NOT NULL DEFAULT FALSE;",
	}

	for _, q := range queries {
		log.Printf("Executing: %s", q)
		_, err := sqlDB.Exec(q)
		if err != nil {
			log.Printf("FAILED: %v", err)
		} else {
			log.Println("SUCCESS")
		}
	}

	log.Println("Schema repair completed")
}
