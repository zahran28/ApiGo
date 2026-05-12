package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"

	"zaza/internal/config"
	"zaza/internal/database"
	postgresRepo "zaza/internal/repository/postgres"
	redisRepo "zaza/internal/repository/redis"
	"zaza/internal/usecase"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	os.Setenv("APP_ENV", "development")
	os.Setenv("ADMIN_IP_ALLOWLIST", "") // disable for test
	cfg := config.Load()

	dbPlus, err := database.NewPostgres(cfg)
	if err != nil {
		log.Fatal(err)
	}
	defer dbPlus.Close()

	rdb := database.NewRedis(cfg)
	defer rdb.Close()

	gormDB, err := gorm.Open(postgres.New(postgres.Config{
		Conn: dbPlus,
	}), &gorm.Config{})
	if err != nil {
		log.Fatal(err)
	}

	authRepo := postgresRepo.NewAuthRepository(dbPlus)
	productRepo := postgresRepo.NewProductRepository(gormDB)
	cartRepo := redisRepo.NewCartRepository(rdb)
	addrRepo := postgresRepo.NewAddressRepository(gormDB)
	orderRepo := postgresRepo.NewOrderRepository(gormDB)
	reviewRepo := postgresRepo.NewReviewRepository(gormDB)

	uc := usecase.NewOrderUsecase(orderRepo, addrRepo, cartRepo, productRepo, nil, nil, nil, authRepo, reviewRepo, rdb, nil, "")

	stats, err := uc.GetDashboardStats(context.Background())
	if err != nil {
		log.Fatal(err)
	}

	data, _ := json.MarshalIndent(map[string]interface{}{"data": stats}, "", "  ")
	fmt.Println(string(data))
}
