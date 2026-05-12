package main

import (
	"context"
	"fmt"
	"log"
	"zaza/internal/config"
	"zaza/internal/database"
)

func main() {
	cfg := config.Load()
	rdb := database.NewRedis(cfg)
	ctx := context.Background()

	// Check for the specific guest session reported by user
	guestSessionID := "guest_gs_em6plmb"
	cartKey := fmt.Sprintf("cart:%s", guestSessionID)

	fmt.Printf("Checking Redis key: %s\n", cartKey)

	exists, err := rdb.Exists(ctx, cartKey).Result()
	if err != nil {
		log.Fatal(err)
	}

	if exists == 0 {
		fmt.Println("Result: Key does NOT exist in Redis.")
		
		// List some other cart keys to see what's there
		fmt.Println("\nListing other active cart keys:")
		keys, _ := rdb.Keys(ctx, "cart:*").Result()
		for _, k := range keys {
			fmt.Println(" - ", k)
		}
	} else {
		fmt.Println("Result: Key EXISTS.")
		items, err := rdb.HGetAll(ctx, cartKey).Result()
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("Number of items: %d\n", len(items))
		for k, v := range items {
			fmt.Printf(" - Product %s: %s\n", k, v)
		}
	}
}
