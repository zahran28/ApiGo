package main

import (
	"database/sql"
	"fmt"
	"log"
	
	_ "github.com/lib/pq"
)

func main() {
	dsn := "host=localhost user=postgres password=secret dbname=ecommerce_db port=5432 sslmode=disable"
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	rows, err := db.Query("SELECT id, room_id, content FROM chat_messages ORDER BY created_at DESC LIMIT 5")
	if err != nil {
		log.Fatal(err)
	}
	defer rows.Close()

	fmt.Println("Latest Messages:")
	for rows.Next() {
		var id int
		var ro, ct string
		if err := rows.Scan(&id, &ro, &ct); err != nil {
			log.Fatal(err)
		}
		fmt.Printf("[%d] %s: %s\n", id, ro, ct)
	}
	
	var count int
	err = db.QueryRow("SELECT COUNT(*) FROM chat_messages").Scan(&count)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Total messages in DB: %d\n", count)
}
