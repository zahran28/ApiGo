package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"zaza/internal/config"
	"zaza/internal/database"
	postgresRepo "zaza/internal/repository/postgres"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	os.Setenv("APP_ENV", "development")
	cfg := config.Load()

	db, err := database.NewPostgres(cfg)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	gormDB, err := gorm.Open(postgres.New(postgres.Config{
		Conn: db,
	}), &gorm.Config{})
	if err != nil {
		log.Fatal(err)
	}

	productRepo := postgresRepo.NewProductRepository(gormDB)
	totalCategories, lowStockCount, emptyStockCount, activeProducts, inactiveProducts, err := productRepo.CountStats(context.Background(), 10)
	if err != nil {
		fmt.Printf("Error CountStats: %v\n", err)
	} else {
		fmt.Printf("Categories: %d\nLow Stock: %d\nEmpty: %d\nActive: %d\nInactive: %d\n", 
			totalCategories, lowStockCount, emptyStockCount, activeProducts, inactiveProducts)
	}

	orderRepo := postgresRepo.NewOrderRepository(gormDB)
	totalOrders, revenue, pendingOrders, err := orderRepo.GetDashboardStats(context.Background())
	if err != nil {
		fmt.Printf("Error OrderStats: %v\n", err)
	} else {
		fmt.Printf("Orders: %d\nRevenue: %f\nPending: %d\n", totalOrders, revenue, pendingOrders)
	}

	authRepo := postgresRepo.NewAuthRepository(db)
	totalUsers, totalCustomers, totalStaffs, err := authRepo.CountStats(context.Background())
	if err != nil {
		fmt.Printf("Error AuthStats: %v\n", err)
	} else {
		fmt.Printf("Users: %d\nCustomers: %d\nStaff: %d\n", totalUsers, totalCustomers, totalStaffs)
	}

	reviewRepo := postgresRepo.NewReviewRepository(gormDB)
	totalReviews, err := reviewRepo.CountAll(context.Background())
	if err != nil {
		fmt.Printf("Error ReviewStats: %v\n", err)
	} else {
		fmt.Printf("Reviews: %d\n", totalReviews)
	}
}
