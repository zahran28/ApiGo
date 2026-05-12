package main

import (
	"context"
	"fmt"
	"log"

	"zaza/internal/config"
	"zaza/internal/database"
	"zaza/internal/module/auth"
	"zaza/internal/pkg/password"
)

func main() {
	// 1. Load config dari .env
	cfg := config.Load()

	// 2. Konek ke Database (PostgreSQL)
	db, err := database.NewPostgres(cfg)
	if err != nil {
		log.Fatalf("Gagal koneksi database: %v", err)
	}
	defer db.Close()

	// 3. Init Auth Repository
	repo := auth.NewRepository(db)

	ctx := context.Background()

	// 4. Data Admin Baru
	name := "ZahranAdminMaster"
	email := "zahranijtarr@gmail.com"
	plainPassword := "322361zahran" // Ganti dengan password yang diinginkan
	role := "admin"

	fmt.Println("Memeriksa apakah email sudah terdaftar...")
	exists, err := repo.IsEmailExists(ctx, email)
	if err != nil {
		log.Fatalf("Gagal cek email: %v", err)
	}

	if exists {
		log.Printf("Email %s sudah terdaftar di database. Proses dibatalkan.", email)
		return
	}

	fmt.Println("Mengenknripsi password menggunakan Bcrypt bawaan sistem...")
	hashedPassword, err := password.Hash(plainPassword)
	if err != nil {
		log.Fatalf("Gagal hash password: %v", err)
	}

	// 5. Buat model User
	newUser := &auth.User{
		Name:     name,
		Email:    email,
		Password: &hashedPassword,
		Role:     role,
		IsActive: true,
	}

	// 6. Simpan ke database
	fmt.Println("Menyimpan admin ke database...")
	err = repo.CreateUser(ctx, newUser)
	if err != nil {
		log.Fatalf("Gagal membuat user admin: %v", err)
	}

	fmt.Printf("\nSukses! Admin baru berhasil dibuat:\n")
	fmt.Printf("- Nama: %s\n", name)
	fmt.Printf("- Email: %s\n", email)
	fmt.Printf("- Role: %s\n", role)
	fmt.Printf("- Password: %s (Sudah ter-enkripsi di DB)\n", plainPassword)
	
	fmt.Println("\nSilakan gunakan email dan password di atas untuk login melalui API.")
}
