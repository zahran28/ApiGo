package main

import (
	"fmt"
	"log"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	dsn := "postgres://postgres:322371zahran@localhost:2801/hayu?sslmode=disable"
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal(err)
	}

	// Truncate refund_requests table
	// We use Execute to run raw SQL
	err = db.Exec("TRUNCATE TABLE refund_requests CASCADE").Error
	if err != nil {
		log.Fatalf("Failed to truncate refund_requests: %v", err)
	}

	fmt.Println("Successfully cleared all refund history.")
	
	// Optional: Reset order statuses that were marked as REFUNDED back to ORDER for re-testing
	result := db.Table("orders").Where("status = ?", "REFUNDED").Update("status", "ORDER")
	if result.Error != nil {
		fmt.Printf("Warning: Failed to reset order statuses: %v\n", result.Error)
	} else {
		fmt.Printf("Reset %d orders from REFUNDED to ORDER status for re-testing.\n", result.RowsAffected)
	}
}
