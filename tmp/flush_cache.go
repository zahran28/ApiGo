package main

import (
	"context"
	"fmt"
	"os"

	"zaza/internal/config"
	"zaza/internal/database"
)

func main() {
	os.Setenv("APP_ENV", "development")
	cfg := config.Load()

	rdb := database.NewRedis(cfg)
	defer rdb.Close()

	ctx := context.Background()
	
	keys := []string{
		"admin:stats",
		"categories:all",
	}

	for _, k := range keys {
		err := rdb.Del(ctx, k).Err()
		if err != nil {
			fmt.Printf("Error deleting %s: %v\n", k, err)
		} else {
			fmt.Printf("Deleted cache key: %s\n", k)
		}
	}

	// Delete report patterns
	iter := rdb.Scan(ctx, 0, "report:*", 0).Iterator()
	for iter.Next(ctx) {
		err := rdb.Del(ctx, iter.Val()).Err()
		if err != nil {
			fmt.Printf("Error deleting pattern key %s: %v\n", iter.Val(), err)
		} else {
			fmt.Printf("Deleted pattern cache key: %s\n", iter.Val())
		}
	}

	fmt.Println("Cache flush complete.")
}
