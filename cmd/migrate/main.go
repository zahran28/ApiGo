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
	dsn := cfg.DBDSN

	log.Println("Connecting to database...")
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Fatalf("Error connecting to database: %v", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatalf("Error pinging database: %v", err)
	}
	log.Println("INFO PostgreSQL connected successfully")

	schemaFile := "migrations/sql_full/schema.sql"
	log.Printf("Membaca file skema: %s\n", schemaFile)
	content, err := ioutil.ReadFile(schemaFile)
	if err != nil {
		log.Fatalf("Error reading sql file: %v", err)
	}

	log.Println("Mengeksekusi migrasi schema ke database...")
	_, err = db.Exec(string(content))
	if err != nil {
		log.Fatalf("Error executing sql: %v", err)
	}

	fmt.Println("✅ MIGRASI DATABASE BERHASIL! (idempotent)")
	fmt.Println("Semua tabel dan relasi berhasil diperbarui sesuai file schema.sql.")
}
