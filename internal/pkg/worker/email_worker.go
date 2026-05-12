package worker

import (
	"context"
	"encoding/json"
	"log/slog"
	"time"

	"zaza/internal/domain/entity"
	"zaza/internal/pkg/mailer"

	"github.com/redis/go-redis/v9"
)

const (
	EmailQueueKey    = "queue:email:tasks"
	MaxEmailRetries  = 5
)

type EmailTaskType string

const (
	TaskSendOTP               EmailTaskType = "SendOTP"
	TaskSendPasswordReset     EmailTaskType = "SendPasswordReset"
	TaskSendPaymentSuccess    EmailTaskType = "SendPaymentSuccess"
	TaskSendOrderConfirmation EmailTaskType = "SendOrderConfirmation"
	TaskSendRefundSuccess     EmailTaskType = "SendRefundSuccess"
	TaskSendOrderUpdate       EmailTaskType = "SendOrderUpdate"
	TaskSendBroadcast         EmailTaskType = "SendBroadcast"
)

type EmailTask struct {
	Type       EmailTaskType `json:"type"`
	ToEmail    string        `json:"to_email"`
	RetryCount int           `json:"retry_count"`
	
	// Payload varied by type
	OTPCode     string                 `json:"otp_code,omitempty"`
	ResetLink   string                 `json:"reset_link,omitempty"`
	Title       string                 `json:"title,omitempty"`
	Content     string                 `json:"content,omitempty"`
	Order       *entity.Order          `json:"order,omitempty"`
	TrackingURL string                 `json:"tracking_url,omitempty"`
	Status      string                 `json:"status,omitempty"`
	RefundData  *mailer.RefundEmailData `json:"refund_data,omitempty"`
}

type EmailWorker struct {
	rdb    *redis.Client
	mailer mailer.EmailSender
}

func NewEmailWorker(rdb *redis.Client, mailer mailer.EmailSender) *EmailWorker {
	return &EmailWorker{
		rdb:    rdb,
		mailer: mailer,
	}
}

func (w *EmailWorker) Start(ctx context.Context) {
	slog.Info("EmailWorker started", "queue", EmailQueueKey)
	
	for {
		select {
		case <-ctx.Done():
			slog.Info("EmailWorker stopping...")
			return
		default:
			// BLPOP with a timeout to allow checking ctx.Done
			res, err := w.rdb.BLPop(ctx, 5*time.Second, EmailQueueKey).Result()
			if err != nil {
				if err != redis.Nil {
					slog.Debug("EmailWorker BLPop error (timeout is normal)", "error", err)
				}
				continue
			}

			if len(res) < 2 {
				continue
			}

			var task EmailTask
			if err := json.Unmarshal([]byte(res[1]), &task); err != nil {
				slog.Error("Failed to unmarshal email task", "error", err)
				continue
			}

			w.processTask(ctx, task)
		}
	}
}

func (w *EmailWorker) processTask(ctx context.Context, task EmailTask) {
	var err error
	
	slog.Info("Processing email task", "type", task.Type, "to", task.ToEmail, "attempt", task.RetryCount+1)

	switch task.Type {
	case TaskSendOTP:
		err = w.mailer.SendOTP(ctx, task.ToEmail, task.OTPCode)
	case TaskSendPasswordReset:
		err = w.mailer.SendPasswordReset(ctx, task.ToEmail, task.ResetLink)
	case TaskSendBroadcast:
		err = w.mailer.SendBroadcast(ctx, task.ToEmail, task.Title, task.Content)
	case TaskSendRefundSuccess:
		if task.RefundData != nil {
			err = w.mailer.SendRefundSuccessEmail(ctx, task.ToEmail, *task.RefundData)
		}
	case TaskSendOrderConfirmation:
		err = w.mailer.SendOrderConfirmation(ctx, task.ToEmail, task.Order, task.TrackingURL, nil) // PDF attachment queueing not implemented for simplicity
	case TaskSendPaymentSuccess:
		err = w.mailer.SendPaymentSuccess(ctx, task.ToEmail, task.Order, task.TrackingURL)
	case TaskSendOrderUpdate:
		if task.Order != nil {
			err = w.mailer.SendOrderUpdate(ctx, task.ToEmail, task.Order, task.Status, task.Content)
		}
	default:
		slog.Error("Unknown email task type", "type", task.Type)
		return
	}

	if err != nil {
		slog.Warn("Failed to send email", "type", task.Type, "to", task.ToEmail, "error", err)
		w.handleRetry(ctx, task)
		return
	}

	slog.Info("Email sent successfully", "type", task.Type, "to", task.ToEmail)
}

func (w *EmailWorker) handleRetry(ctx context.Context, task EmailTask) {
	if task.RetryCount >= MaxEmailRetries {
		slog.Error("Max email retries reached, discarding task", "type", task.Type, "to", task.ToEmail)
		return
	}

	task.RetryCount++
	
	// Exponential backoff: 10s, 30s, 1m, 5m, 15m
	backoff := time.Duration(task.RetryCount*task.RetryCount*10) * time.Second
	
	slog.Info("Scheduling email retry", "type", task.Type, "to", task.ToEmail, "next_attempt_in", backoff)
	
	// In a real production system, we'd use a ZSET for delayed tasks.
	// For this Phase 4 remediation, we'll use a simple background goroutine to re-queue.
	go func() {
		time.Sleep(backoff)
		data, _ := json.Marshal(task)
		_ = w.rdb.RPush(context.Background(), EmailQueueKey, data).Err()
	}()
}
