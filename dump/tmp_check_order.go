package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type Order struct {
	ID          uint
	OrderNumber string
	Status      string
	GrandTotal  float64
}

func main() {
	dsn := "postgres://postgres:322371zahran@localhost:2801/hayu?sslmode=disable"
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal(err)
	}

	var order Order
	result := db.Where("order_number = ?", "ZAZA-20260330-2ECAB").First(&order)
	if result.Error != nil {
		fmt.Printf("Order not found or error: %v\n", result.Error)
		os.Exit(0)
	}

	fmt.Printf("Order Found: %s\nStatus: %s\nTotal: %f\n", order.OrderNumber, order.Status, order.GrandTotal)
}
