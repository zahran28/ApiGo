package main

import (
	"log"
	"zaza/internal/config"
	"zaza/internal/database"
	"zaza/internal/domain/entity"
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

	var m entity.SupportMessage
	err = db.First(&m, 4).Error
	if err != nil {
		log.Printf("ID 4 NOT FOUND: %v", err)
		return
	}

	log.Printf("ID: %d, Status: '%s', WA: %v, Email: %v", m.ID, m.Status, m.RepliedViaWA, m.RepliedViaEmail)
}
