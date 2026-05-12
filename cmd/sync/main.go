package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"zaza/internal/config"
	"zaza/internal/database"
	"zaza/internal/domain/entity"
	"zaza/internal/pkg/search"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

func main() {
	fmt.Println("🚀 Starting Products Synchronization to Elasticsearch...")
	cfg := config.Load()

	// 1. Database Connection
	db, err := database.NewPostgres(cfg)
	if err != nil {
		log.Fatalf("Failed to connect to Postgres: %v", err)
	}
	defer db.Close()

	gormDB, err := gorm.Open(postgres.New(postgres.Config{
		Conn: db,
	}), &gorm.Config{
		Logger: gormlogger.Default.LogMode(gormlogger.Silent),
	})
	if err != nil {
		log.Fatalf("Failed to initialize GORM: %v", err)
	}

	// 2. Elasticsearch Connection
	searchRepo, err := search.NewElasticsearchRepository(cfg)
	if err != nil {
		log.Fatalf("Failed to connect to Elasticsearch: %v", err)
	}

	// 🔍 Purge Old Index (CRIT-12): Ensure only current DB records are searchable
	fmt.Println("🧹 Purging old Elasticsearch index...")
	if err := searchRepo.DeleteIndex(context.Background()); err != nil {
		fmt.Printf("⚠️  Warning during index purge: %v (If index doesn't exist, this is normal)\n", err)
	}

	// 3. Sync Logic
	ctx := context.Background()
	var totalProcessed int64
	batchSize := 500

	fmt.Printf("📦 Fetching products in batches of %d...\n", batchSize)

	startTime := time.Now()

	var products []entity.Product
	err = gormDB.Model(&entity.Product{}).FindInBatches(&products, batchSize, func(tx *gorm.DB, batch int) error {
		for _, p := range products {
			if err := searchRepo.IndexProduct(ctx, &p); err != nil {
				fmt.Printf("⚠️  Failed to index product ID %s: %v\n", p.ID, err)
				continue
			}
			totalProcessed++
		}

		fmt.Printf("✅ Batch %d processed (%d products so far)\n", batch, totalProcessed)
		return nil
	}).Error

	if err != nil {
		log.Fatalf("❌ Synchronization failed: %v", err)
	}

	duration := time.Since(startTime)
	fmt.Println("\n✨ Synchronization Complete!")
	fmt.Printf("📊 Total Products Indexed: %d\n", totalProcessed)
	fmt.Printf("⏱️  Time Elapsed: %v\n", duration)
}
