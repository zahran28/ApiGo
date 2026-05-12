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

	var count int
	db.Raw("SELECT count(*) FROM information_schema.columns WHERE table_name='support_messages' AND column_name='deleted_at'").Scan(&count)
	log.Printf("DELETED_AT EXISTS: %d", count)

	db.Raw("SELECT count(*) FROM information_schema.columns WHERE table_name='support_messages' AND column_name='updated_at'").Scan(&count)
	log.Printf("UPDATED_AT EXISTS: %d", count)
}
