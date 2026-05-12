package usecase

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"log"
	"net"
	"net/http"
	"strings"
	"time"

	"zaza/internal/domain/entity"
	"zaza/internal/domain/repository"
	"zaza/internal/domain/usecase"
	"zaza/internal/pkg/apperror"
	"zaza/internal/pkg/mailer"
)

type newsletterUsecase struct {
	newsletterRepo repository.NewsletterRepository
	authRepo       repository.AuthRepository
	mailer         mailer.EmailSender
}

func NewNewsletterUsecase(
	newsletterRepo repository.NewsletterRepository,
	authRepo repository.AuthRepository,
	mailer mailer.EmailSender,
) usecase.NewsletterUsecase {
	return &newsletterUsecase{
		newsletterRepo: newsletterRepo,
		authRepo:       authRepo,
		mailer:         mailer,
	}
}

var disposableDomains = map[string]bool{
	"mailinator.com":    true,
	"yopmail.com":       true,
	"temp-mail.org":     true,
	"guerrillamail.com": true,
	"10minutemail.com":  true,
	"dispostable.com":   true,
	"maildrop.cc":       true,
	"bugmenot.com":      true,
}

func (u *newsletterUsecase) isRealEmail(email string) bool {
	parts := strings.Split(email, "@")
	if len(parts) != 2 {
		return false
	}
	domain := strings.ToLower(parts[1])

	// 1. Check disposable list
	if disposableDomains[domain] {
		return false
	}

	// 2. The "Fake Detector": Check MX records with context timeout
	// If domain has no MX records, it's a fake/garbage domain.
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	mx, err := net.DefaultResolver.LookupMX(ctx, domain)
	if err != nil || len(mx) == 0 {
		return false
	}

	return true
}

func (u *newsletterUsecase) Subscribe(ctx context.Context, email string) error {
	email = strings.TrimSpace(strings.ToLower(email))

	// 1. Instant Fake Detection (Disposable + DNS check)
	if !u.isRealEmail(email) {
		return apperror.New(http.StatusBadRequest, "INVALID_EMAIL", "Alamat email tidak valid atau domain tidak terdaftar.")
	}

	// 2. Member Check (Deduplication)
	user, err := u.authRepo.GetByEmail(ctx, email)
	if err == nil && user != nil {
		return apperror.New(http.StatusConflict, "ALREADY_REGISTERED", "Email ini sudah terdaftar sebagai member ZAZA.")
	}

	// 3. Existing Subscriber Check
	existing, err := u.newsletterRepo.FindByEmail(ctx, email)
	if err == nil && existing != nil {
		return apperror.New(http.StatusConflict, "ALREADY_SUBSCRIBED", "Email ini sudah terdaftar di newsletter kami.")
	}

	// 4. Save as Verified (Instant Success)
	now := time.Now()
	sub := &entity.NewsletterSubscriber{
		Email:      email,
		IsVerified: true,
		IsActive:   true,
		VerifiedAt: &now,
	}

	if err := u.newsletterRepo.Subscribe(ctx, sub); err != nil {
		return apperror.Wrap(http.StatusInternalServerError, "DATABASE_ERROR", "Gagal mendaftar", err)
	}

	// Send Welcome in background
	go func() {
		_ = u.sendWelcome(context.Background(), email)
	}()

	return nil
}

func (u *newsletterUsecase) Verify(ctx context.Context, token string) error {
	// Not used in "One-Step" flow, but kept for interface compatibility
	return nil
}

func (u *newsletterUsecase) Unsubscribe(ctx context.Context, email string) error {
	return u.newsletterRepo.Unsubscribe(ctx, email)
}

func (u *newsletterUsecase) generateToken() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func (u *newsletterUsecase) sendWelcome(ctx context.Context, email string) error {
	if u.mailer == nil {
		return nil
	}
	subject := "Welcome to ZAZA Newsletter"
	body := "Thank you for subscribing! You will receive our latest updates and exclusive offers."
	err := u.mailer.SendRaw(ctx, email, subject, body)
	if err != nil {
		log.Printf("[NEWSLETTER] Failed to send welcome email to %s: %v", email, err)
	}
	return err
}
