package worker

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"

	"zaza/internal/domain/entity"
	"zaza/internal/domain/repository"
	"zaza/internal/pkg/jwt"
	"zaza/internal/pkg/mailer"
)

// StartOrderDeliveryCompletionWorker runs a periodic background job
// to auto-complete orders that have passed their estimated delivery date.
func StartOrderDeliveryCompletionWorker(ctx context.Context, orderRepo repository.OrderRepository, mailClient *mailer.Mailer, frontendURL string, jwtSecret string, mgo *mongo.Client) {
	ticker := time.NewTicker(30 * time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			slog.Info("OrderDeliveryCompletionWorker stopped")
			return
		case <-ticker.C:
			processAutoCompletion(context.Background(), orderRepo, mailClient, frontendURL, jwtSecret, mgo)
		}
	}
}

func processAutoCompletion(ctx context.Context, orderRepo repository.OrderRepository, mailClient *mailer.Mailer, frontendURL string, jwtSecret string, mgo *mongo.Client) {
	// Find orders with status DELIVERY and past estimated_delivery_at
	orders, err := orderRepo.FindDeliveryOrdersPastEstimate(ctx, time.Now())
	if err != nil {
		slog.Error("Failed to fetch delivery orders for autocomplete", "error", err)
		return
	}

	for _, order := range orders {
		var procErr error
		// Retry mechanism up to 3 times
		for attempt := 1; attempt <= 3; attempt++ {
			procErr = orderRepo.WithTx(ctx, func(txRepo repository.OrderRepository) error {
				// Update status to DONE
				updateParam := repository.UpdateOrderStatusParam{
					Status: entity.OrderStatusDone,
				}
				if err := txRepo.UpdateStatus(ctx, order.ID, updateParam); err != nil {
					return err
				}

				// Insert History
				history := &entity.OrderStatusHistory{
					OrderID:     order.ID,
					Status:      entity.OrderStatusDone,
					Description: "Order automatically marked as done (delivery estimate passed)",
					CreatedAt:   time.Now(),
					UpdatedAt:   time.Now(),
				}
				if err := txRepo.CreateHistory(ctx, history); err != nil {
					return err
				}
				return nil
			})
			
			if procErr == nil {
				break // success
			}
			slog.Warn("Failed to auto-complete order, retrying...", "order_id", order.ID, "attempt", attempt, "error", procErr)
			time.Sleep(time.Duration(attempt) * 500 * time.Millisecond) // Exponential-ish backoff
		}

		if procErr != nil {
			slog.Error("Failed to auto-complete order after 3 retries", "order_id", order.ID, "error", procErr)
			// Log to MongoDB worker_errors collection
			if mgo != nil {
				// MED-13: Use consistent database name for logs
				col := mgo.Database("zaza_logs").Collection("worker_errors")
				_, _ = col.InsertOne(ctx, bson.M{
					"worker":            "OrderDeliveryCompletion",
					"order_id":          order.ID,
					"error":             procErr.Error(),
					"permanent_failure": true,
					"timestamp":         time.Now(),
				})
			}
			continue
		}

		slog.Info("Order auto-completed", "order_id", order.ID, "order_number", order.OrderNumber)

		if mailClient != nil {
			go func(o entity.Order) {
				// MED-15: Safety check for nil address or empty email
				if o.Address == nil || o.Address.Email == "" {
					slog.Warn("Skipping autocomplete email: address or email is missing", "order_id", o.ID)
					return
				}

				links := make(map[string]string)
				for _, item := range o.Items {
					token, err := jwt.GenerateReviewToken(o.UserID, item.ProductID, o.ID, jwtSecret)
					if err == nil {
						links[item.ProductName] = fmt.Sprintf("%s/review?token=%s", frontendURL, token)
					}
				}
				if len(links) > 0 {
					_ = mailClient.SendOrderDeliveredEmail(o.Address.Email, o.OrderNumber, links)
				}
			}(order)
		}
	}
}
