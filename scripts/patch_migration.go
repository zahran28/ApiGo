package main

import (
	"log"
	"zaza/internal/config"
	"zaza/internal/database"
)

// Script ini menambahkan kolom-kolom baru yang belum ada di Database Anda
// Aman dijalankan berkali-kali karena memakai IF NOT EXISTS
func main() {
	cfg := config.Load()
	db, err := database.NewPostgres(cfg)
	if err != nil {
		log.Fatalf("db connect failed: %v", err)
	}
	defer db.Close()

	migrations := []struct {
		name  string
		query string
	}{
		{
			"add is_featured to categories",
			`ALTER TABLE categories ADD COLUMN IF NOT EXISTS is_featured BOOLEAN DEFAULT false`,
		},
		{
			"add badge to products",
			`ALTER TABLE products ADD COLUMN IF NOT EXISTS badge VARCHAR(50) DEFAULT ''`,
		},
		{
			"add original_price to products",
			`ALTER TABLE products ADD COLUMN IF NOT EXISTS original_price NUMERIC(12, 2) DEFAULT 0`,
		},
		{
			"add discount_start_at to products",
			`ALTER TABLE products ADD COLUMN IF NOT EXISTS discount_start_at TIMESTAMP WITH TIME ZONE`,
		},
		{
			"add discount_end_at to products",
			`ALTER TABLE products ADD COLUMN IF NOT EXISTS discount_end_at TIMESTAMP WITH TIME ZONE`,
		},
	}

	for _, m := range migrations {
		_, err := db.Exec(m.query)
		if err != nil {
			log.Printf("WARN [%s]: %v", m.name, err)
		} else {
			log.Printf("OK   [%s]", m.name)
		}
	}

	log.Println("✅ Patch migration selesai!")
}
