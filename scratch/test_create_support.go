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

	msg := entity.SupportMessage{
		Name:    "Test User",
		Email:   "test@example.com",
		Phone:   "0812345678",
		Subject: "Test Subject",
		Message: "Test Message",
		Status:  "PENDING",
	}

	log.Println("Testing Create SupportMessage...")
	err = db.Create(&msg).Error
	if err != nil {
		log.Printf("CREATE FAILED: %v", err)
	} else {
		log.Printf("CREATE SUCCESS: ID %d", msg.ID)
	}
}
