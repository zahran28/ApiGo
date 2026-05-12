package main

import (
	"fmt"
	"log"
	"zaza/internal/config"
	"zaza/internal/domain/entity"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	cfg := config.Load()

	// 1. Check DB
	fmt.Println("⏳ Connecting to Database...")
	db, err := gorm.Open(postgres.Open(cfg.DBDSN), &gorm.Config{})
	if err != nil {
		log.Fatalf("❌ Failed to connect to DB: %v", err)
	}

	var count int64
	db.Model(&entity.Product{}).Count(&count)
	fmt.Printf("📦 Products in DB: %d\n", count)

	var activeCount int64
	db.Model(&entity.Product{}).Where("is_active = ?", true).Count(&activeCount)
	fmt.Printf("✅ Active Products in DB: %d\n", activeCount)

	if count > 0 {
		var p entity.Product
		db.First(&p)
		fmt.Printf("📄 Sample Product: %s | Active: %v | Price: %.2f | Stock: %d\n", p.Name, p.IsActive, p.Price, p.Stock)
	}

	fmt.Println("\n✨ Diagnostic complete.")
}
