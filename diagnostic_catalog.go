package main

import (
	"context"
	"fmt"
	"log"
	"zaza/internal/config"
	"zaza/internal/domain/entity"
	"zaza/internal/pkg/search"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	cfg := config.Load()

	// 1. Check DB
	db, err := gorm.Open(postgres.Open(cfg.DBDSN), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to DB: %v", err)
	}

	var count int64
	db.Model(&entity.Product{}).Count(&count)
	fmt.Printf("📦 Products in DB: %d\n", count)

	var activeCount int64
	db.Model(&entity.Product{}).Where("is_active = ?", true).Count(&activeCount)
	fmt.Printf("✅ Active Products in DB: %d\n", activeCount)

	// 2. Check ES
	searchRepo, err := search.NewElasticsearchRepository(cfg)
	if err == nil {
		ids, total, err := searchRepo.SearchProducts(context.Background(), "", "", 0, 0, 10, 0)
		if err != nil {
			fmt.Printf("❌ ES Search Error: %v\n", err)
		} else {
			fmt.Printf("🔍 ES Search Total: %d | Found IDs: %v\n", total, ids)
		}
	} else {
		fmt.Printf("❌ ES Connection Error: %v\n", err)
	}
}
