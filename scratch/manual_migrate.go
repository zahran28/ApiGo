package main

import (
	"log"
	"zaza/internal/config"
	"zaza/internal/database"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	cfg := config.Load()
	sqlDB, err := database.NewPostgres(cfg)
	if err != nil {
		log.Fatal(err)
	}

	db, err := gorm.Open(postgres.New(postgres.Config{
		Conn: sqlDB,
	}), &gorm.Config{})
	if err != nil {
		log.Fatal(err)
	}

	sql := `
	ALTER TABLE support_messages ADD COLUMN IF NOT EXISTS replied_via_email BOOLEAN NOT NULL DEFAULT FALSE;
	ALTER TABLE support_messages ADD COLUMN IF NOT EXISTS replied_via_wa BOOLEAN NOT NULL DEFAULT FALSE;
	`
	err = db.Exec(sql).Error
	if err != nil {
		log.Fatal(err)
	}

	log.Println("Manual migration for reply flags completed successfully")
}
