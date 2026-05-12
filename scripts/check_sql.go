package main

import (
	"context"
	"fmt"
	"log"
	
	"zaza/internal/config"
	"zaza/internal/database"
)

func main() {
	cfg := config.Load()
	db, err := database.NewPostgres(cfg)
	if err != nil {
		log.Fatalf("db err: %v", err)
	}
	defer db.Close()

	query := `
		SELECT 
			p.id, p.category_id, p.sku, p.name, p.slug, p.description, p.price, 
			p.original_price, p.discount_start_at, p.discount_end_at, p.stock, 
			p.attributes, p.images, p.is_active, p.meta_title, p.meta_description, 
			p.badge, p.created_at, p.updated_at,
			c.name, c.slug
		FROM products p
		LEFT JOIN categories c ON p.category_id = c.id
		WHERE p.deleted_at IS NULL ORDER BY p.created_at DESC LIMIT 8 OFFSET 0`

	rows, err := db.QueryContext(context.Background(), query)
	if err != nil {
		log.Fatalf("QUERY FAILED: %v", err)
	}
	defer rows.Close()

	fmt.Println("QUERY SUCCESS")
}
