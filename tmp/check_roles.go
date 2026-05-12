package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"zaza/internal/config"
	"zaza/internal/database"
)

func main() {
	os.Setenv("APP_ENV", "development")
	cfg := config.Load()

	db, err := database.NewPostgres(cfg)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	rows, err := db.QueryContext(context.Background(), "SELECT email, role FROM users")
	if err != nil {
		log.Fatal(err)
	}
	defer rows.Close()

	for rows.Next() {
		var email, role string
		if err := rows.Scan(&email, &role); err != nil {
			log.Fatal(err)
		}
		fmt.Printf("Email: %s, Role: %s\n", email, role)
	}
}
