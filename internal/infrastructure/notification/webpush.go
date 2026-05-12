package notification

import (
	"context"
	"encoding/json"
	"log/slog"

	"zaza/internal/config"
	"zaza/internal/domain/entity"
	"zaza/internal/domain/repository"

	"github.com/SherClockHolmes/webpush-go"
)

// WebPushService handles sending notifications via browser Web Push API.
type WebPushService struct {
	publicKey  string
	privateKey string
	email      string
	repo       repository.PushRepository
}

func NewWebPushService(cfg *config.Config, repo repository.PushRepository) *WebPushService {
	return &WebPushService{
		publicKey:  cfg.VapidPublicKey,
		privateKey: cfg.VapidPrivateKey,
		email:      cfg.VapidEmail,
		repo:       repo,
	}
}

// SendPush sends a notification to all subscribed devices of a user.
func (s *WebPushService) SendPush(ctx context.Context, userID int64, title, message string, data map[string]interface{}) error {
	if s.publicKey == "" || s.privateKey == "" {
		return nil // Web Push not configured
	}

	subs, err := s.repo.GetByUserID(ctx, userID)
	if err != nil {
		return err
	}

	payload := map[string]interface{}{
		"title":   title,
		"body":    message,
		"data":    data,
		"icon":    "/logo.png",
		"badge":   "/badge.png",
	}
	payloadBytes, _ := json.Marshal(payload)

	for _, sub := range subs {
		go func(sub entity.PushSubscription) {
			subscription := webpush.Subscription{
				Endpoint: sub.Endpoint,
				Keys: webpush.Keys{
					P256dh: sub.P256dh,
					Auth:   sub.Auth,
				},
			}

			resp, err := webpush.SendNotification(payloadBytes, &subscription, &webpush.Options{
				Subscriber:      s.email,
				VAPIDPublicKey:  s.publicKey,
				VAPIDPrivateKey: s.privateKey,
				TTL:             30,
			})

			if err != nil {
				slog.Error("Failed to send web push", "error", err, "endpoint", sub.Endpoint)
				return
			}
			defer resp.Body.Close()

			// If status is 410 (Gone) or 404 (Not Found), the subscription is invalid
			if resp.StatusCode == 410 || resp.StatusCode == 404 {
				slog.Info("Removing invalid push subscription", "endpoint", sub.Endpoint)
				_ = s.repo.DeleteByEndpoint(context.Background(), sub.Endpoint)
			}
		}(sub)
	}

	return nil
}
