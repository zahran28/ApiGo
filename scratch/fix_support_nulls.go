package main

import (
	"context"
	"log"
	"zaza/internal/config"
	"zaza/internal/database"
	"zaza/internal/domain/entity"
)

func main() {
	cfg := config.Load()
	db, err := database.ConnectPostgres(cfg)
	if err != nil {
		log.Fatal(err)
	}

	result := db.Model(&entity.SupportMessage{}).
		Where("replied_via_wa IS NULL").
		Update("replied_via_wa", false)
	log.Printf("Fixed WA: %d rows", result.RowsAffected)

	result = db.Model(&entity.SupportMessage{}).
		Where("replied_via_email IS NULL").
		Update("replied_via_email", false)
	log.Printf("Fixed Email: %d rows", result.RowsAffected)

	log.Println("Database fix completed")
}
