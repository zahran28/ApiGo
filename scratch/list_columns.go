package main

import (
	"log"
	"zaza/internal/config"
	"zaza/internal/database"
)

func main() {
	cfg := config.Load()
	sqlDB, err := database.NewPostgres(cfg)
	if err != nil {
		log.Fatal(err)
	}

	rows, err := sqlDB.Query("SELECT column_name FROM information_schema.columns WHERE table_name = 'support_messages'")
	if err != nil {
		log.Fatal(err)
	}
	defer rows.Close()

	log.Println("Columns in support_messages:")
	for rows.Next() {
		var name string
		rows.Scan(&name)
		log.Printf("- %s", name)
	}
}
