package postgres

import (
	"context"
	"time"
	"zaza/internal/domain/entity"
	"zaza/internal/domain/repository"

	"gorm.io/gorm"
)

type affiliateRepository struct {
	db *gorm.DB
}

func NewAffiliateRepository(db *gorm.DB) repository.AffiliateRepository {
	return &affiliateRepository{db: db}
}

// --- Affiliate CRUD ---

func (r *affiliateRepository) CreateAffiliate(ctx context.Context, aff *entity.Affiliate) error {
	return r.db.WithContext(ctx).Create(aff).Error
}

func (r *affiliateRepository) GetAffiliateByID(ctx context.Context, id int64) (*entity.Affiliate, error) {
	var aff entity.Affiliate
	err := r.db.WithContext(ctx).Where("id = ?", id).Preload("User").First(&aff).Error
	if err != nil {
		return nil, err
	}
	return &aff, nil
}

func (r *affiliateRepository) GetAffiliateByUserID(ctx context.Context, userID int64) (*entity.Affiliate, error) {
	var aff entity.Affiliate
	err := r.db.WithContext(ctx).Where("user_id = ?", userID).Preload("User").First(&aff).Error
	if err != nil {
		return nil, err
	}
	return &aff, nil
}

func (r *affiliateRepository) GetAffiliateByCode(ctx context.Context, code string) (*entity.Affiliate, error) {
	var aff entity.Affiliate
	err := r.db.WithContext(ctx).Where("code = ?", code).First(&aff).Error
	if err != nil {
		return nil, err
	}
	return &aff, nil
}

func (r *affiliateRepository) UpdateAffiliate(ctx context.Context, aff *entity.Affiliate) error {
	return r.db.WithContext(ctx).Omit("User").Save(aff).Error
}

func (r *affiliateRepository) GetAllAffiliates(ctx context.Context, limit, offset int) ([]entity.Affiliate, int64, error) {
	var affiliates []entity.Affiliate
	var total int64

	query := r.db.WithContext(ctx).Model(&entity.Affiliate{})
	query.Count(&total)

	err := query.Limit(limit).Offset(offset).Preload("User").Order("created_at DESC").Find(&affiliates).Error
	return affiliates, total, err
}

// --- Referrals ---

func (r *affiliateRepository) CreateReferral(ctx context.Context, ref *entity.AffiliateReferral) error {
	return r.db.WithContext(ctx).Create(ref).Error
}

func (r *affiliateRepository) GetReferralByOrderID(ctx context.Context, orderID int64) (*entity.AffiliateReferral, error) {
	var ref entity.AffiliateReferral
	err := r.db.WithContext(ctx).Where("order_id = ?", orderID).First(&ref).Error
	if err != nil {
		return nil, err
	}
	return &ref, nil
}

func (r *affiliateRepository) GetReferralsByAffiliateID(ctx context.Context, affiliateID int64, limit, offset int) ([]entity.AffiliateReferral, int64, error) {
	var referrals []entity.AffiliateReferral
	var total int64

	query := r.db.WithContext(ctx).Model(&entity.AffiliateReferral{}).Where("affiliate_id = ?", affiliateID)
	query.Count(&total)

	err := query.Limit(limit).Offset(offset).Preload("Order").Order("created_at DESC").Find(&referrals).Error
	return referrals, total, err
}

func (r *affiliateRepository) UpdateReferralStatus(ctx context.Context, id int64, status entity.ReferralStatus) error {
	return r.db.WithContext(ctx).Model(&entity.AffiliateReferral{}).
		Where("id = ?", id).Update("status", status).Error
}

// --- Payouts ---

func (r *affiliateRepository) CreatePayout(ctx context.Context, p *entity.AffiliatePayout) error {
	return r.db.WithContext(ctx).Create(p).Error
}

func (r *affiliateRepository) GetPayoutByID(ctx context.Context, id int64) (*entity.AffiliatePayout, error) {
	var p entity.AffiliatePayout
	err := r.db.WithContext(ctx).Where("id = ?", id).Preload("Affiliate.User").First(&p).Error
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *affiliateRepository) GetPayoutsByAffiliateID(ctx context.Context, affiliateID int64, limit, offset int) ([]entity.AffiliatePayout, int64, error) {
	var payouts []entity.AffiliatePayout
	var total int64

	query := r.db.WithContext(ctx).Model(&entity.AffiliatePayout{}).Where("affiliate_id = ?", affiliateID)
	query.Count(&total)

	err := query.Limit(limit).Offset(offset).Order("created_at DESC").Find(&payouts).Error
	return payouts, total, err
}

func (r *affiliateRepository) GetAllPayouts(ctx context.Context, status string, limit, offset int) ([]entity.AffiliatePayout, int64, error) {
	var payouts []entity.AffiliatePayout
	var total int64

	query := r.db.WithContext(ctx).Model(&entity.AffiliatePayout{})
	if status != "" {
		query = query.Where("status = ?", status)
	}
	query.Count(&total)

	err := query.Limit(limit).Offset(offset).
		Preload("Affiliate.User").
		Order("created_at DESC").Find(&payouts).Error
	return payouts, total, err
}

func (r *affiliateRepository) UpdatePayout(ctx context.Context, p *entity.AffiliatePayout) error {
	return r.db.WithContext(ctx).Save(p).Error
}

// --- Analytics ---

// GetDailyStats aggregates commission earned per day for the past N days.
func (r *affiliateRepository) GetDailyStats(ctx context.Context, affiliateID int64, days int) ([]entity.AffiliateDailyStat, error) {
	type raw struct {
		Date             string  `gorm:"column:date"`
		Conversions      int64   `gorm:"column:conversions"`
		CommissionEarned float64 `gorm:"column:commission_earned"`
	}

	var rows []raw
	err := r.db.WithContext(ctx).Raw(`
		SELECT 
			TO_CHAR(created_at AT TIME ZONE 'UTC', 'YYYY-MM-DD') AS date,
			COUNT(*) AS conversions,
			COALESCE(SUM(commission_amount), 0) AS commission_earned
		FROM affiliate_referrals
		WHERE affiliate_id = ?
		  AND status = 'COMPLETED'
		  AND created_at >= NOW() - (INTERVAL '1 day' * ?)
		GROUP BY date
		ORDER BY date ASC
	`, affiliateID, days).Scan(&rows).Error
	if err != nil {
		return nil, err
	}

	stats := make([]entity.AffiliateDailyStat, len(rows))
	for i, row := range rows {
		stats[i] = entity.AffiliateDailyStat{
			Date:             row.Date,
			Conversions:      row.Conversions,
			CommissionEarned: row.CommissionEarned,
		}
	}
	return stats, nil
}

// --- Transactional Helpers ---

func (r *affiliateRepository) WithTransaction(ctx context.Context, fn func(tx *gorm.DB) error) error {
	return r.db.WithContext(ctx).Transaction(fn)
}

// UpdateAffiliateBalance atomically adjusts balance.
// For positive amounts (earned commission): also increments total_earned.
// For negative amounts (payout): only decreases balance.
func (r *affiliateRepository) UpdateAffiliateBalance(ctx context.Context, tx *gorm.DB, affiliateID int64, amount float64) error {
	db := tx
	if db == nil {
		db = r.db
	}

	if amount < 0 {
		// Payout: decrease balance only
		return db.WithContext(ctx).Exec(
			"UPDATE affiliates SET balance = balance + ? WHERE id = ?",
			amount, affiliateID,
		).Error
	}

	// Earned commission: increase both balance and total_earned
	return db.WithContext(ctx).Exec(
		"UPDATE affiliates SET balance = balance + ?, total_earned = total_earned + ? WHERE id = ?",
		amount, amount, affiliateID,
	).Error
}

// IncrementReferralCount atomically increments total_completed_referrals and
// recalculates the tier/commission_rate based on thresholds.
func (r *affiliateRepository) IncrementReferralCount(ctx context.Context, tx *gorm.DB, affiliateID int64) error {
	db := tx
	if db == nil {
		db = r.db
	}

	return db.WithContext(ctx).Exec(`
		UPDATE affiliates
		SET
			total_completed_referrals = total_completed_referrals + 1,
			tier = CASE
				WHEN total_completed_referrals + 1 >= 51 THEN 'GOLD'
				WHEN total_completed_referrals + 1 >= 11 THEN 'SILVER'
				ELSE 'BRONZE'
			END,
			commission_rate = CASE
				WHEN total_completed_referrals + 1 >= 51 THEN 10.0
				WHEN total_completed_referrals + 1 >= 11 THEN 7.0
				ELSE 5.0
			END
		WHERE id = ?
	`, affiliateID).Error
}

// utilHelper
func nowPtr() *time.Time {
	t := time.Now()
	return &t
}
