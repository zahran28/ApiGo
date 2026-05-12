package main

import (
	"fmt"
	"log"
	"zaza/internal/config"
	"zaza/internal/database"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	cfg := config.Load()

	db, err := database.NewPostgres(cfg)
	if err != nil {
		log.Fatalf("failed to connect database: %v", err)
	}
	defer db.Close()

	gormDB, err := gorm.Open(postgres.New(postgres.Config{
		Conn: db,
	}), &gorm.Config{})
	if err != nil {
		log.Fatalf("gorm init failed: %v", err)
	}

	// Create Category
	err = gormDB.Exec("INSERT INTO categories (id, name, slug) VALUES ('22222222-2222-2222-2222-222222222222', 'Mens', 'mens') ON CONFLICT (id) DO NOTHING").Error
	if err != nil {
		log.Printf("category insert err: %v", err)
	}

	// Create Product 1 with valid UUID
	err = gormDB.Exec("INSERT INTO products (id, category_id, sku, name, slug, price, stock, description) VALUES ('11111111-1111-1111-1111-111111111111', '22222222-2222-2222-2222-222222222222', 'LFC-MENS-01', 'LFC Nike Mens 24/25 Home Stadium Jersey', 'fsdfsdf', 110.00, 10, 'The new LFC Home Kit. Inspired by Rome 84, Built for today.') ON CONFLICT (id) DO NOTHING").Error
	if err != nil {
		log.Printf("product insert err: %v", err)
	}

	fmt.Println("Database seeded with dummy Product ID 11111111-1111-1111-1111-111111111111 successfully!")
}
