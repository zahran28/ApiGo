package logger

import (
	"context"
	"log"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
)

func LogSystemError(client *mongo.Client, errType string, message interface{}, stack string) {
	// Tetap print ke console sebagai cadangan terakhir
	log.Printf("🚨 [%s]: %v\nStack Trace:\n%s", errType, message, stack)

	if client == nil {
		return
	}

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		collection := client.Database("zaza_logs").Collection("system_errors")
		_, err := collection.InsertOne(ctx, map[string]interface{}{
			"type":       errType,
			"message":    message,
			"stack":      stack, // Ini penting buat tau baris kode mana yang rusak
			"created_at": time.Now(),
		})
		if err != nil {
			log.Println("Gagal simpan error log ke Mongo:", err)
		}
	}()
}
