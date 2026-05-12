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

	log.Println("Starting AutoMigrate for SupportMessage...")
	err = db.AutoMigrate(&entity.SupportMessage{})
	if err != nil {
		log.Fatal(err)
	}
	log.Println("AutoMigrate completed successfully")
}
