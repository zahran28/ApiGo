package main

import (
	"fmt"
	"log"
	"zaza/internal/config"
	"zaza/internal/database"
	"zaza/internal/domain/entity"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	cfg := config.Load()
	db, err := database.NewPostgres(cfg)
	if err != nil {
		log.Fatal(err)
	}
	gormDB, err := gorm.Open(postgres.New(postgres.Config{Conn: db}), &gorm.Config{})
	if err != nil {
		log.Fatal(err)
	}

	var orders []entity.Order
	gormDB.Where("status = ?", "PICKING").Find(&orders)

	fmt.Printf("Ditemukan %d pesanan dengan status PICKING:\n", len(orders))
	for _, o := range orders {
		staffIDStr := "NULL"
		if o.PickingStaffID != nil {
			staffIDStr = fmt.Sprintf("%d", *o.PickingStaffID)
		}
		fmt.Printf("- Order #%d: StaffID=%s, Locked=%v, AssignedAt=%v\n", o.ID, staffIDStr, o.IsLocked, o.AssignedAt)
	}
    
    var users []entity.User
    gormDB.Where("role IN ('staff', 'admin')").Find(&users)
    fmt.Println("\nStatus Staff (LastActiveAt):")
    for _, u := range users {
        fmt.Printf("- %s (ID %d): %v\n", u.Name, u.ID, u.LastActiveAt)
    }
}
