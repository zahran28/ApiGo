package main

import (
	"database/sql"
	"fmt"
	"io/ioutil"
	"log"

	_ "github.com/lib/pq"
	"zaza/internal/config"
)

func main() {
	log.Println("Memuat konfigurasi environment...")
	cfg := config.Load()

	log.Println("Connecting to database...")
	db, err := sql.Open("postgres", cfg.DBDSN)
	if err != nil {
		log.Fatalf("Error connecting to database: %v", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatalf("Error pinging database: %v", err)
	}
	log.Println("INFO PostgreSQL connected successfully")

	schemaFile := "migrations/20260418000001_logistic_workflow.up.sql"
	log.Printf("Membaca file migrasi: %s\n", schemaFile)
	content, err := ioutil.ReadFile(schemaFile)
	if err != nil {
		log.Fatalf("Error reading sql file: %v", err)
	}

	log.Println("Mengeksekusi migrasi logistic_workflow ke database...")
	_, err = db.Exec(string(content))
	if err != nil {
		log.Fatalf("Error executing sql: %v", err)
	}

	fmt.Println("✅ MIGRASI logistic_workflow BERHASIL!")
}
