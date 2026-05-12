package repository

import (
	"context"
	"zaza/internal/domain/entity"

	"gorm.io/gorm"
)

// AffiliateRepository defines the persistence contract for the Affiliate system.
type AffiliateRepository interface {
	// Partner CRUD
	CreateAffiliate(ctx context.Context, aff *entity.Affiliate) error
	GetAffiliateByID(ctx context.Context, id int64) (*entity.Affiliate, error)
	GetAffiliateByUserID(ctx context.Context, userID int64) (*entity.Affiliate, error)
	GetAffiliateByCode(ctx context.Context, code string) (*entity.Affiliate, error)
	UpdateAffiliate(ctx context.Context, aff *entity.Affiliate) error
	GetAllAffiliates(ctx context.Context, limit, offset int) ([]entity.Affiliate, int64, error)

	// Referrals
	CreateReferral(ctx context.Context, ref *entity.AffiliateReferral) error
	GetReferralByOrderID(ctx context.Context, orderID int64) (*entity.AffiliateReferral, error)
	GetReferralsByAffiliateID(ctx context.Context, affiliateID int64, limit, offset int) ([]entity.AffiliateReferral, int64, error)
	UpdateReferralStatus(ctx context.Context, id int64, status entity.ReferralStatus) error

	// Payouts
	CreatePayout(ctx context.Context, p *entity.AffiliatePayout) error
	GetPayoutByID(ctx context.Context, id int64) (*entity.AffiliatePayout, error)
	GetPayoutsByAffiliateID(ctx context.Context, affiliateID int64, limit, offset int) ([]entity.AffiliatePayout, int64, error)
	GetAllPayouts(ctx context.Context, status string, limit, offset int) ([]entity.AffiliatePayout, int64, error)
	UpdatePayout(ctx context.Context, p *entity.AffiliatePayout) error

	// Analytics — returns aggregated daily commissions for a given period
	GetDailyStats(ctx context.Context, affiliateID int64, days int) ([]entity.AffiliateDailyStat, error)

	// Transactional helpers
	WithTransaction(ctx context.Context, fn func(tx *gorm.DB) error) error
	// UpdateAffiliateBalance atomically adjusts balance (and total_earned for positive amounts).
	UpdateAffiliateBalance(ctx context.Context, tx *gorm.DB, affiliateID int64, amount float64) error
	// IncrementReferralCount atomically bumps TotalCompletedReferrals and recalculates tier.
	IncrementReferralCount(ctx context.Context, tx *gorm.DB, affiliateID int64) error
}
