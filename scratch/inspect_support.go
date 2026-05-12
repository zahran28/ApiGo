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

	var msgs []entity.SupportMessage
	err = db.Find(&msgs).Error
	if err != nil {
		log.Fatal(err)
	}

	log.Printf("Total messages in DB: %d", len(msgs))
	for _, m := range msgs {
		log.Printf("ID: %d, Status: '%s', Name: %s, Email: %s", m.ID, m.Status, m.Name, m.Email)
	}
}
