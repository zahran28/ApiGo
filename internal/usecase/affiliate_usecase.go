package usecase

import (
	"context"
	"fmt"
	"log/slog"
	"strconv"
	"time"
	"zaza/internal/domain/entity"
	"zaza/internal/domain/repository"
	domainUsecase "zaza/internal/domain/usecase"
	"zaza/internal/pkg/apperror"

	"gorm.io/gorm"
)

type affiliateUsecase struct {
	repo      repository.AffiliateRepository
	authRepo  repository.AuthRepository
	orderRepo repository.OrderRepository
}

// NewAffiliateUsecase creates a new AffiliateUsecase implementation.
func NewAffiliateUsecase(repo repository.AffiliateRepository, authRepo repository.AuthRepository, orderRepo repository.OrderRepository) domainUsecase.AffiliateUsecase {
	return &affiliateUsecase{
		repo:      repo,
		authRepo:  authRepo,
		orderRepo: orderRepo,
	}
}

// Register enrolls a user in the affiliate program.
// The user must not already be registered and the code must be unique.
// Terms must be accepted separately via AcceptTerms.
func (u *affiliateUsecase) Register(ctx context.Context, userID int64, req *domainUsecase.RegisterAffiliateRequest) error {
	existing, _ := u.repo.GetAffiliateByUserID(ctx, userID)
	if existing != nil {
		return apperror.WithMessage(apperror.ErrConflict, "Anda sudah terdaftar dalam program afiliasi")
	}

	existingCode, _ := u.repo.GetAffiliateByCode(ctx, req.Code)
	if existingCode != nil {
		return apperror.WithMessage(apperror.ErrConflict, "Kode afiliasi sudah digunakan orang lain, pilih kode lain")
	}

	// Update user info (phone)
	user, err := u.authRepo.GetByID(ctx, userID)
	if err != nil {
		fmt.Printf("[DEBUG] RegisterAffiliate: Failed to get user profile: %v\n", err)
	} else {
		if req.Phone != "" {
			if errUpdate := u.authRepo.UpdateUserBasicInfo(ctx, userID, user.Name, &req.Phone); errUpdate != nil {
				fmt.Printf("[DEBUG] RegisterAffiliate: Failed to update user phone: %v\n", errUpdate)
			}
		}
	}

	aff := &entity.Affiliate{
		UserID:              userID,
		Code:                req.Code,
		CommissionRate:      5.0,
		Tier:                entity.AffiliateTierBronze,
		Status:              entity.AffiliateStatusActive,
		IsActive:            true,
		DefaultPayoutMethod: entity.PayoutMethodBank,
	}

	if err := u.repo.CreateAffiliate(ctx, aff); err != nil {
		fmt.Printf("[DEBUG] RegisterAffiliate: DATABASE ERROR creating affiliate record: %v\n", err)
		return apperror.WithMessage(apperror.ErrInternalServer, "Gagal mendaftarkan afiliasi. Hubungi admin.")
	}

	return nil
}

// AcceptTerms records the timestamp when a partner accepts the T&C.
func (u *affiliateUsecase) AcceptTerms(ctx context.Context, userID int64) error {
	aff, err := u.repo.GetAffiliateByUserID(ctx, userID)
	if err != nil {
		fmt.Printf("[DEBUG] AcceptTerms: Affiliate profile not found for user %d: %v\n", userID, err)
		return apperror.WithMessage(apperror.ErrNotFound, "Profil afiliasi tidak ditemukan")
	}

	now := time.Now()
	aff.TermsAcceptedAt = &now
	aff.Status = entity.AffiliateStatusActive

	if err := u.repo.UpdateAffiliate(ctx, aff); err != nil {
		fmt.Printf("[DEBUG] AcceptTerms: DATABASE ERROR updating affiliate terms: %v\n", err)
		return apperror.WithMessage(apperror.ErrInternalServer, "Gagal menyetujui S&K di database.")
	}

	return nil
}

// GetDashboard returns the full dashboard payload for the partner portal.
func (u *affiliateUsecase) GetDashboard(ctx context.Context, userID int64) (*domainUsecase.AffiliateDashboardResponse, error) {
	aff, err := u.repo.GetAffiliateByUserID(ctx, userID)
	if err != nil {
		return nil, apperror.WithMessage(apperror.ErrNotFound, "Profil afiliasi tidak ditemukan. Silakan mendaftar terlebih dahulu.")
	}

	refs, total, _ := u.repo.GetReferralsByAffiliateID(ctx, aff.ID, 5, 0)

	// Calculate total paid out
	payouts, _, _ := u.repo.GetPayoutsByAffiliateID(ctx, aff.ID, 1000, 0)
	var totalPaid float64
	for _, p := range payouts {
		if p.Status == entity.PayoutStatusPaid {
			totalPaid += p.Amount
		}
	}

	// Tier progress calculation
	var nextTierIn int64
	var tierProgressPct float64
	switch aff.Tier {
	case entity.AffiliateTierBronze:
		nextTierIn = 11 - aff.TotalCompletedReferrals
		tierProgressPct = float64(aff.TotalCompletedReferrals) / 11.0 * 100
	case entity.AffiliateTierSilver:
		fromSilver := aff.TotalCompletedReferrals - 11
		nextTierIn = 51 - aff.TotalCompletedReferrals
		tierProgressPct = float64(fromSilver) / 40.0 * 100
	case entity.AffiliateTierGold:
		nextTierIn = 0
		tierProgressPct = 100
	}

	if tierProgressPct > 100 {
		tierProgressPct = 100
	}

	return &domainUsecase.AffiliateDashboardResponse{
		Affiliate:       aff,
		TotalOrders:     total,
		TotalPayouts:    totalPaid,
		RecentRefs:      refs,
		NextTierIn:      nextTierIn,
		TierProgressPct: tierProgressPct,
	}, nil
}

func (u *affiliateUsecase) GetMyReferrals(ctx context.Context, userID int64, limit, offset int) ([]entity.AffiliateReferral, int64, error) {
	aff, err := u.repo.GetAffiliateByUserID(ctx, userID)
	if err != nil {
		return nil, 0, apperror.WithMessage(apperror.ErrNotFound, "Profil afiliasi tidak ditemukan")
	}
	return u.repo.GetReferralsByAffiliateID(ctx, aff.ID, limit, offset)
}

func (u *affiliateUsecase) GetMyPayouts(ctx context.Context, userID int64, limit, offset int) ([]entity.AffiliatePayout, int64, error) {
	aff, err := u.repo.GetAffiliateByUserID(ctx, userID)
	if err != nil {
		return nil, 0, apperror.WithMessage(apperror.ErrNotFound, "Profil afiliasi tidak ditemukan")
	}
	return u.repo.GetPayoutsByAffiliateID(ctx, aff.ID, limit, offset)
}

// RequestPayout submits a withdrawal request.
// The balance is immediately deducted to prevent double-spending.
// Admin must then approve and mark as PAID.
func (u *affiliateUsecase) RequestPayout(ctx context.Context, userID int64, req *domainUsecase.RequestPayoutRequest) error {
	aff, err := u.repo.GetAffiliateByUserID(ctx, userID)
	if err != nil {
		return apperror.WithMessage(apperror.ErrNotFound, "Profil afiliasi tidak ditemukan")
	}

	if req.Amount < 50000 {
		return apperror.WithMessage(apperror.ErrBadRequest, "Minimal penarikan adalah Rp 50.000")
	}
	if aff.Balance < req.Amount {
		return apperror.WithMessage(apperror.ErrBadRequest, "Saldo tidak mencukupi")
	}

	method := entity.PayoutMethod(req.Method)
	payout := &entity.AffiliatePayout{
		AffiliateID:       aff.ID,
		Amount:            req.Amount,
		Method:            method,
		BankName:          req.BankName,
		BankAccountNumber: req.BankAccountNumber,
		BankAccountName:   req.BankAccountName,
		EwalletProvider:   req.EwalletProvider,
		EwalletNumber:     req.EwalletNumber,
		IsStoreCredit:     req.IsStoreCredit,
		Status:            entity.PayoutStatusPending,
	}

	return u.repo.WithTransaction(ctx, func(tx *gorm.DB) error {
		// Lock balance immediately to prevent double-spending
		if err := u.repo.UpdateAffiliateBalance(ctx, tx, aff.ID, -req.Amount); err != nil {
			return err
		}
		return u.repo.CreatePayout(ctx, payout)
	})
}

// GetAnalytics returns aggregated daily stats for the given period.
func (u *affiliateUsecase) GetAnalytics(ctx context.Context, userID int64, period string) (*domainUsecase.AffiliateAnalyticsResponse, error) {
	aff, err := u.repo.GetAffiliateByUserID(ctx, userID)
	if err != nil {
		return nil, apperror.WithMessage(apperror.ErrNotFound, "Profil afiliasi tidak ditemukan")
	}

	days := 30
	switch period {
	case "7d":
		days = 7
	case "90d":
		days = 90
	}

	stats, err := u.repo.GetDailyStats(ctx, aff.ID, days)
	if err != nil {
		return nil, err
	}

	var totalEarned float64
	var totalOrders int64
	for _, s := range stats {
		totalEarned += s.CommissionEarned
		totalOrders += s.Conversions
	}

	// Simple conversion rate: conversions / days
	convRate := 0.0
	if days > 0 {
		convRate = float64(totalOrders) / float64(days)
	}

	return &domainUsecase.AffiliateAnalyticsResponse{
		Period:         period,
		DailyStats:     stats,
		TotalOrders:    totalOrders,
		TotalEarned:    totalEarned,
		ConversionRate: convRate,
	}, nil
}

// UpdateSettings persists the partner's payout preferences.
func (u *affiliateUsecase) UpdateSettings(ctx context.Context, userID int64, req *domainUsecase.UpdateAffiliateSettingsRequest) error {
	aff, err := u.repo.GetAffiliateByUserID(ctx, userID)
	if err != nil {
		return apperror.WithMessage(apperror.ErrNotFound, "Profil afiliasi tidak ditemukan")
	}

	if req.DefaultPayoutMethod != "" {
		aff.DefaultPayoutMethod = entity.PayoutMethod(req.DefaultPayoutMethod)
	}
	aff.DefaultBankName = req.DefaultBankName
	aff.DefaultBankAccNumber = req.DefaultBankAccNumber
	aff.DefaultBankAccName = req.DefaultBankAccName
	aff.DefaultEwalletProvider = req.DefaultEwalletProvider
	aff.DefaultEwalletNumber = req.DefaultEwalletNumber

	return u.repo.UpdateAffiliate(ctx, aff)
}

// UseBalanceForShopping deducts the affiliate balance for use as a checkout payment method.
// The caller (checkout usecase) is responsible for recording the transaction.
func (u *affiliateUsecase) UseBalanceForShopping(ctx context.Context, userID int64, amount float64) error {
	aff, err := u.repo.GetAffiliateByUserID(ctx, userID)
	if err != nil {
		return apperror.WithMessage(apperror.ErrNotFound, "Profil afiliasi tidak ditemukan")
	}
	if aff.Balance < amount {
		return apperror.WithMessage(apperror.ErrBadRequest, "Saldo afiliasi tidak mencukupi")
	}

	return u.repo.UpdateAffiliateBalance(ctx, nil, aff.ID, -amount)
}

// --- Admin ---

func (u *affiliateUsecase) GetAllAffiliates(ctx context.Context, limit, offset int) ([]entity.Affiliate, int64, error) {
	return u.repo.GetAllAffiliates(ctx, limit, offset)
}

func (u *affiliateUsecase) GetAllPayouts(ctx context.Context, status string, limit, offset int) ([]entity.AffiliatePayout, int64, error) {
	return u.repo.GetAllPayouts(ctx, status, limit, offset)
}

// UpdatePayoutStatus is used by admin to approve, reject, or mark a payout as paid.
func (u *affiliateUsecase) UpdatePayoutStatus(ctx context.Context, payoutID int64, req *domainUsecase.UpdatePayoutStatusRequest) error {
	payout, err := u.repo.GetPayoutByID(ctx, payoutID)
	if err != nil {
		return apperror.WithMessage(apperror.ErrNotFound, "Payout tidak ditemukan")
	}

	newStatus := entity.PayoutStatus(req.Status)
	payout.Status = newStatus
	payout.AdminNotes = req.AdminNotes
	payout.ReferenceNumber = req.ReferenceNumber

	if newStatus == entity.PayoutStatusPaid {
		now := time.Now()
		payout.ProcessedAt = &now
	}

	// If rejected, refund the balance back to the partner
	if newStatus == entity.PayoutStatusRejected {
		return u.repo.WithTransaction(ctx, func(tx *gorm.DB) error {
			if err := u.repo.UpdateAffiliateBalance(ctx, tx, payout.AffiliateID, payout.Amount); err != nil {
				return err
			}
			return u.repo.UpdatePayout(ctx, payout)
		})
	}

	return u.repo.UpdatePayout(ctx, payout)
}

// --- System Hook ---

// ProcessCommission is triggered after an order status changes to DONE.
// It calculates and credits the commission to the referring affiliate.
func (u *affiliateUsecase) ProcessCommission(ctx context.Context, orderID int64) error {
	order, err := u.orderRepo.FindByID(ctx, orderID)
	if err != nil || order.AffiliateCode == "" {
		return nil // No affiliate or order not found
	}

	if order.Status != entity.OrderStatusDone {
		return nil // Only process when order is DONE
	}

	// Idempotency: skip if commission already completed
	existing, _ := u.repo.GetReferralByOrderID(ctx, orderID)
	if existing != nil && existing.Status == entity.ReferralStatusCompleted {
		return nil
	}

	aff, err := u.repo.GetAffiliateByCode(ctx, order.AffiliateCode)
	if err != nil || !aff.IsActive || aff.Status == entity.AffiliateStatusSuspended {
		return nil
	}

	// SEC-01: Prevent Self-Commission (Affiliate buying using their own link)
	if aff.UserID == order.UserID {
		slog.Warn("ProcessCommission: Skipping self-commission", "order_id", orderID, "user_id", order.UserID)
		return nil
	}

	// Use live commission rate from DB (reflects tier at time of payment)
	commission := (aff.CommissionRate / 100.0) * order.TotalAmount

	return u.repo.WithTransaction(ctx, func(tx *gorm.DB) error {
		if existing != nil {
			// Update existing pending referral
			if err := u.repo.UpdateReferralStatus(ctx, existing.ID, entity.ReferralStatusCompleted); err != nil {
				return err
			}
		} else {
			// Create new referral record
			referral := &entity.AffiliateReferral{
				AffiliateID:      aff.ID,
				OrderID:          orderID,
				CommissionAmount: commission,
				Status:           entity.ReferralStatusCompleted,
			}
			if err := u.repo.CreateReferral(ctx, referral); err != nil {
				return err
			}
		}

		// Credit commission to balance
		if err := u.repo.UpdateAffiliateBalance(ctx, tx, aff.ID, commission); err != nil {
			return err
		}

		// Increment referral count and recalculate tier atomically
		return u.repo.IncrementReferralCount(ctx, tx, aff.ID)
	})
}

// parseID is a local helper to convert string IDs to int64.
func parseID(s string) int64 {
	id, _ := strconv.ParseInt(s, 10, 64)
	return id
}
