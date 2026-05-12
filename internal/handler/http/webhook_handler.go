package http

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"

	svix "github.com/svix/svix-webhooks/go"
	"zaza/internal/config"
	"zaza/internal/domain/usecase"
	"zaza/internal/pkg/apperror"
)

// ResendEventType merepresentasikan jenis event dari Resend webhook.
type ResendEventType = string

const (
	EventEmailSent       ResendEventType = "email.sent"
	EventEmailDelivered  ResendEventType = "email.delivered"
	EventEmailBounced    ResendEventType = "email.bounced"
	EventEmailComplained ResendEventType = "email.complained"
	EventEmailClicked    ResendEventType = "email.clicked"
	EventEmailOpened     ResendEventType = "email.opened"
)

// ResendWebhookPayload adalah struktur payload yang dikirim oleh Resend.
type ResendWebhookPayload struct {
	Type      ResendEventType    `json:"type"`
	CreatedAt string             `json:"created_at"`
	Data      ResendWebhookData  `json:"data"`
}

// ResendWebhookData berisi informasi detail dari event email.
type ResendWebhookData struct {
	EmailID   string   `json:"email_id"`
	From      string   `json:"from"`
	To        []string `json:"to"`
	Subject   string   `json:"subject"`
	CreatedAt string   `json:"created_at"`
}

// WebhookHandler menangani incoming webhook requests dari layanan eksternal.
type WebhookHandler struct {
	cfg     *config.Config
	orderUC usecase.OrderUsecase
	authUC  usecase.AuthUsecase
}

// NewWebhookHandler membuat instance WebhookHandler baru.
func NewWebhookHandler(cfg *config.Config, orderUC usecase.OrderUsecase, authUC usecase.AuthUsecase) *WebhookHandler {
	return &WebhookHandler{cfg: cfg, orderUC: orderUC, authUC: authUC}
}

// HandleResend menerima dan memverifikasi webhook payload dari Resend.
// Endpoint: POST /api/v1/webhooks/resend
//
// Verifikasi signature dilakukan menggunakan Svix library dengan
// RESEND_WEBHOOK_SECRET yang dikonfigurasi di environment variables.
func (h *WebhookHandler) HandleResend(w http.ResponseWriter, r *http.Request) {
	if h.cfg.ResendWebhookSecret == "" {
		slog.Error("ResendWebhook: RESEND_WEBHOOK_SECRET is not configured")
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal server error"})
		return
	}

	// Baca raw body — WAJIB sebelum parse apapun agar Svix bisa verifikasi signature
	payload, err := io.ReadAll(r.Body)
	if err != nil {
		slog.Error("ResendWebhook: failed to read body", "err", err)
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "failed to read request body"})
		return
	}
	defer r.Body.Close()

	// Inisialisasi Svix webhook verifier dengan signing secret
	wh, err := svix.NewWebhook(h.cfg.ResendWebhookSecret)
	if err != nil {
		slog.Error("ResendWebhook: failed to init svix verifier", "err", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal server error"})
		return
	}

	// Verifikasi signature menggunakan headers yang dikirim Resend (via Svix)
	if err := wh.Verify(payload, r.Header); err != nil {
		slog.Warn("ResendWebhook: invalid signature", "err", err)
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "invalid webhook signature"})
		return
	}

	// Parse payload
	var event ResendWebhookPayload
	if err := json.Unmarshal(payload, &event); err != nil {
		slog.Error("ResendWebhook: failed to parse payload", "err", err)
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid payload"})
		return
	}

	slog.Info("ResendWebhook: event received",
		"type", event.Type,
		"email_id", event.Data.EmailID,
		"to", event.Data.To,
		"subject", event.Data.Subject,
	)

	// Proses event berdasarkan tipenya — tambahkan business logic di sini
	switch event.Type {
	case EventEmailDelivered:
		// TODO: update status pengiriman email di DB jika diperlukan
		slog.Info("ResendWebhook: email delivered", "email_id", event.Data.EmailID)
	case EventEmailBounced:
		slog.Warn("ResendWebhook: email bounced", "email_id", event.Data.EmailID, "to", event.Data.To)
		for _, email := range event.Data.To {
			// Find user by email and deactivate if found
			if err := h.deactivateUserByEmail(r.Context(), email, "Email bounced"); err != nil {
				slog.Error("ResendWebhook: failed to deactivate bounced user", "email", email, "err", err)
			}
		}
	case EventEmailComplained:
		slog.Warn("ResendWebhook: email complained (spam)", "email_id", event.Data.EmailID, "to", event.Data.To)
		for _, email := range event.Data.To {
			if err := h.deactivateUserByEmail(r.Context(), email, "Marked as spam (Bounced)"); err != nil {
				slog.Error("ResendWebhook: failed to deactivate complained user", "email", email, "err", err)
			}
		}
	case EventEmailSent:
		slog.Info("ResendWebhook: email sent", "email_id", event.Data.EmailID)
	case EventEmailOpened:
		slog.Info("ResendWebhook: email opened", "email_id", event.Data.EmailID)
	case EventEmailClicked:
		slog.Info("ResendWebhook: email link clicked", "email_id", event.Data.EmailID)
	default:
		slog.Info("ResendWebhook: unhandled event type", "type", event.Type)
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// HandleBiteship menerima webhook payload dari Biteship dan memverifikasi HMAC-SHA256.
// Endpoint: POST /api/v1/webhooks/biteship
func (h *WebhookHandler) HandleBiteship(w http.ResponseWriter, r *http.Request) {
	// Baca raw body terlebih dahulu sebelum apapun
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20) // 1 MB limit
	payload, err := io.ReadAll(r.Body)
	if err != nil {
		slog.Error("BiteshipWebhook: failed to read body", "err", err)
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "failed to read body"})
		return
	}
	defer r.Body.Close()

	// Verifikasi HMAC-SHA256 jika secret dikonfigurasi
	if h.cfg.BiteshipWebhookSecret != "" {
		signature := r.Header.Get("Biteship-Signature")
		if signature == "" {
			slog.Warn("BiteshipWebhook: missing Biteship-Signature header")
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "missing webhook signature"})
			return
		}

		// Hitung HMAC-SHA256 dari raw payload menggunakan secret
		mac := hmac.New(sha256.New, []byte(h.cfg.BiteshipWebhookSecret))
		mac.Write(payload)
		expectedSig := hex.EncodeToString(mac.Sum(nil))

		// Constant-time comparison untuk mencegah timing attack
		expectedBytes, _ := hex.DecodeString(expectedSig)
		receivedBytes, err := hex.DecodeString(signature)
		if err != nil || !hmac.Equal(expectedBytes, receivedBytes) {
			slog.Warn("BiteshipWebhook: invalid HMAC signature", "received", signature)
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "invalid webhook signature"})
			return
		}

		slog.Info("BiteshipWebhook: signature verified successfully")
	} else {
		// MED-12: Fail closed — reject webhooks when secret is not configured.
		slog.Error("BiteshipWebhook: BITESHIP_WEBHOOK_SECRET not configured — rejecting request")
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "webhook signature verification not configured"})
		return
	}

	var data map[string]interface{}
	if err := json.Unmarshal(payload, &data); err != nil {
		slog.Error("BiteshipWebhook: invalid payload json", "err", err)
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid payload json"})
		return
	}

	// Proses webhook event — return 200 agar Biteship tidak retry terus
	if err := h.orderUC.HandleBiteshipWebhook(r.Context(), data); err != nil {
		slog.Error("BiteshipWebhook: failed to handle event", "err", err)
		// Return 200 tetap agar Biteship tidak spam retry; error sudah di-log
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// writeJSON adalah helper untuk menulis JSON response.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v) //nolint:errcheck
}

func (h *WebhookHandler) deactivateUserByEmail(ctx context.Context, email, reason string) error {
	// MED-V2-07: Use direct query instead of O(N) search
	err := h.authUC.DeactivateByEmail(ctx, email, reason)
	if err != nil {
		// Ignore not found errors from webhooks (could be external emails)
	// LOW-01: Use errors.Is for proper error unwrapping comparison.
	if errors.Is(err, apperror.ErrNotFound) {
			return nil
		}
		return err
	}
	return nil
}
