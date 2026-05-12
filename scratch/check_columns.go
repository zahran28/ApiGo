package main

import (
	"log"
	"zaza/internal/config"
	"zaza/internal/database"
)

func main() {
	cfg := config.Load()
	db, err := database.ConnectPostgres(cfg)
	if err != nil {
		log.Fatal(err)
	}

	var count int
	err = db.Raw("SELECT count(*) FROM information_schema.columns WHERE table_name='support_messages' AND column_name='replied_via_wa'").Scan(&count).Error
	if err != nil {
		log.Fatal(err)
	}

	if count == 0 {
		log.Println("COLUMN replied_via_wa MISSING!")
	} else {
		log.Println("COLUMN replied_via_wa EXISTS.")
	}

	err = db.Raw("SELECT count(*) FROM information_schema.columns WHERE table_name='support_messages' AND column_name='replied_via_email'").Scan(&count).Error
	if err != nil {
		log.Fatal(err)
	}

	if count == 0 {
		log.Println("COLUMN replied_via_email MISSING!")
	} else {
		log.Println("COLUMN replied_via_email EXISTS.")
	}
}
