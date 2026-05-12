package usecase

import (
	"context"
	"zaza/internal/domain/entity"
)

// --- Request / Response DTOs ---

type RegisterAffiliateRequest struct {
	Code  string `json:"code" validate:"required,min=3,max=20,alphanum"`
	Phone string `json:"phone" validate:"required"`
}

type AcceptTermsRequest struct{}

type UpdateAffiliateSettingsRequest struct {
	DefaultPayoutMethod    string `json:"default_payout_method"`
	DefaultBankName        string `json:"default_bank_name"`
	DefaultBankAccNumber   string `json:"default_bank_account_number"`
	DefaultBankAccName     string `json:"default_bank_account_name"`
	DefaultEwalletProvider string `json:"default_ewallet_provider"`
	DefaultEwalletNumber   string `json:"default_ewallet_number"`
}

type RequestPayoutRequest struct {
	Amount          float64 `json:"amount" validate:"required,gt=0"`
	Method          string  `json:"method" validate:"required"` // BANK or EWALLET
	// Bank
	BankName          string `json:"bank_name"`
	BankAccountNumber string `json:"bank_account_number"`
	BankAccountName   string `json:"bank_account_name"`
	// E-Wallet
	EwalletProvider string `json:"ewallet_provider"`
	EwalletNumber   string `json:"ewallet_number"`
	// Store credit
	IsStoreCredit bool `json:"is_store_credit"`
}

type UpdatePayoutStatusRequest struct {
	Status          string `json:"status" validate:"required"` // APPROVED, REJECTED, PAID
	AdminNotes      string `json:"admin_notes"`
	ReferenceNumber string `json:"reference_number"`
}

// AffiliateDashboardResponse is the full payload for the partner dashboard.
type AffiliateDashboardResponse struct {
	Affiliate          *entity.Affiliate          `json:"affiliate"`
	TotalOrders        int64                      `json:"total_orders"`
	TotalPayouts       float64                    `json:"total_payouts"`
	RecentRefs         []entity.AffiliateReferral `json:"recent_referrals"`
	NextTierIn         int64                      `json:"next_tier_in"`      // referrals needed
	TierProgressPct    float64                    `json:"tier_progress_pct"` // 0–100
}

// AffiliateAnalyticsResponse is the payload for the analytics page.
type AffiliateAnalyticsResponse struct {
	Period        string                       `json:"period"`  // "7d", "30d", "90d"
	DailyStats    []entity.AffiliateDailyStat  `json:"daily_stats"`
	TotalOrders   int64                        `json:"total_orders"`
	TotalEarned   float64                      `json:"total_earned"`
	ConversionRate float64                     `json:"conversion_rate"`
}

// --- Interface ---

// AffiliateUsecase is the business-logic contract for the affiliate program.
type AffiliateUsecase interface {
	// Partner self-service
	Register(ctx context.Context, userID int64, req *RegisterAffiliateRequest) error
	AcceptTerms(ctx context.Context, userID int64) error
	GetDashboard(ctx context.Context, userID int64) (*AffiliateDashboardResponse, error)
	GetMyReferrals(ctx context.Context, userID int64, limit, offset int) ([]entity.AffiliateReferral, int64, error)
	GetMyPayouts(ctx context.Context, userID int64, limit, offset int) ([]entity.AffiliatePayout, int64, error)
	RequestPayout(ctx context.Context, userID int64, req *RequestPayoutRequest) error
	GetAnalytics(ctx context.Context, userID int64, period string) (*AffiliateAnalyticsResponse, error)
	UpdateSettings(ctx context.Context, userID int64, req *UpdateAffiliateSettingsRequest) error

	// Balance spend — deducts balance for use as checkout payment
	UseBalanceForShopping(ctx context.Context, userID int64, amount float64) error

	// Admin
	GetAllAffiliates(ctx context.Context, limit, offset int) ([]entity.Affiliate, int64, error)
	GetAllPayouts(ctx context.Context, status string, limit, offset int) ([]entity.AffiliatePayout, int64, error)
	UpdatePayoutStatus(ctx context.Context, payoutID int64, req *UpdatePayoutStatusRequest) error

	// System/Order Hooks — called by order/checkout usecase
	ProcessCommission(ctx context.Context, orderID int64) error
}
