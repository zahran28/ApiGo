package entity

import (
	"time"
)

// AffiliateTier represents the commission tier of the affiliate partner.
type AffiliateTier string

const (
	AffiliateTierBronze AffiliateTier = "BRONZE" // 0–10 completed referrals: 5%
	AffiliateTierSilver AffiliateTier = "SILVER" // 11–50 completed referrals: 7%
	AffiliateTierGold   AffiliateTier = "GOLD"   // 51+ completed referrals: 10%
)

// AffiliateStatus represents whether the affiliate account is active.
type AffiliateStatus string

const (
	AffiliateStatusActive    AffiliateStatus = "ACTIVE"
	AffiliateStatusInactive  AffiliateStatus = "INACTIVE"
	AffiliateStatusSuspended AffiliateStatus = "SUSPENDED"
)

// PayoutMethod defines how the partner receives their commissions.
type PayoutMethod string

const (
	PayoutMethodBank    PayoutMethod = "BANK"
	PayoutMethodEwallet PayoutMethod = "EWALLET"
	PayoutMethodCredit  PayoutMethod = "STORE_CREDIT" // Spend balance at ZAZA
)

// Affiliate represents a registered affiliate partner.
// UserID links to the existing ZAZA user account — no separate login.
// Commission tiers are auto-calculated based on TotalCompletedReferrals:
//   - BRONZE (default):  5% commission
//   - SILVER (11–50):    7% commission
//   - GOLD (51+):       10% commission
type Affiliate struct {
	ID                      int64           `json:"id" gorm:"primaryKey;autoIncrement"`
	UserID                  int64           `json:"user_id" gorm:"not null;unique"`
	User                    *User           `json:"user,omitempty" gorm:"foreignKey:UserID"`
	Code                    string          `json:"code" gorm:"uniqueIndex;not null"`
	CommissionRate          float64         `json:"commission_rate" gorm:"default:5.0"`
	Tier                    AffiliateTier   `json:"tier" gorm:"type:varchar(20);default:'BRONZE'"`
	Balance                 float64         `json:"balance" gorm:"default:0"`
	TotalEarned             float64         `json:"total_earned" gorm:"default:0"`
	TotalCompletedReferrals int64           `json:"total_completed_referrals" gorm:"default:0"`
	Status                  AffiliateStatus `json:"status" gorm:"type:varchar(20);default:'ACTIVE'"`
	IsActive                bool            `json:"is_active" gorm:"default:true"`
	// Payout preference — defaults saved so partners don't re-enter every time
	DefaultPayoutMethod    PayoutMethod `json:"default_payout_method" gorm:"type:varchar(20);default:'BANK'"`
	DefaultBankName        string       `json:"default_bank_name" gorm:"column:default_bank_name"`
	DefaultBankAccNumber   string       `json:"default_bank_account_number" gorm:"column:default_bank_account_number"`
	DefaultBankAccName     string       `json:"default_bank_account_name" gorm:"column:default_bank_account_name"`
	DefaultEwalletProvider string       `json:"default_ewallet_provider" gorm:"column:default_ewallet_provider"`
	DefaultEwalletNumber   string       `json:"default_ewallet_number" gorm:"column:default_ewallet_number"`
	// Compliance
	TermsAcceptedAt *time.Time `json:"terms_accepted_at"`
	SuspendedReason string     `json:"suspended_reason,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

// TierCommissionRate returns the correct commission percentage based on tier.
func (a *Affiliate) TierCommissionRate() float64 {
	switch a.Tier {
	case AffiliateTierGold:
		return 10.0
	case AffiliateTierSilver:
		return 7.0
	default:
		return 5.0
	}
}

// RecalculateTier updates the Tier field based on TotalCompletedReferrals.
// Call this whenever a referral is completed.
func (a *Affiliate) RecalculateTier() {
	switch {
	case a.TotalCompletedReferrals >= 51:
		a.Tier = AffiliateTierGold
		a.CommissionRate = 10.0
	case a.TotalCompletedReferrals >= 11:
		a.Tier = AffiliateTierSilver
		a.CommissionRate = 7.0
	default:
		a.Tier = AffiliateTierBronze
		a.CommissionRate = 5.0
	}
}

// NextTierThreshold returns how many more referrals needed to reach the next tier.
func (a *Affiliate) NextTierThreshold() int64 {
	switch a.Tier {
	case AffiliateTierBronze:
		return 11 - a.TotalCompletedReferrals
	case AffiliateTierSilver:
		return 51 - a.TotalCompletedReferrals
	default:
		return 0 // GOLD is max tier
	}
}

type ReferralStatus string

const (
	ReferralStatusPending   ReferralStatus = "PENDING"
	ReferralStatusCompleted ReferralStatus = "COMPLETED"
	ReferralStatusCancelled ReferralStatus = "CANCELLED"
)

// AffiliateReferral records a conversion (order that came via a referral link).
type AffiliateReferral struct {
	ID               int64          `json:"id" gorm:"primaryKey;autoIncrement"`
	AffiliateID      int64          `json:"affiliate_id" gorm:"not null"`
	Affiliate        *Affiliate     `json:"affiliate,omitempty" gorm:"foreignKey:AffiliateID"`
	OrderID          int64          `json:"order_id" gorm:"not null"`
	Order            *Order         `json:"order,omitempty" gorm:"foreignKey:OrderID"`
	CommissionAmount float64        `json:"commission_amount"`
	Status           ReferralStatus `json:"status" gorm:"default:'PENDING'"`
	CreatedAt        time.Time      `json:"created_at"`
	UpdatedAt        time.Time      `json:"updated_at"`
}

type PayoutStatus string

const (
	PayoutStatusPending  PayoutStatus = "PENDING"
	PayoutStatusApproved PayoutStatus = "APPROVED"
	PayoutStatusRejected PayoutStatus = "REJECTED"
	PayoutStatusPaid     PayoutStatus = "PAID"
)

// AffiliatePayout is a withdrawal request submitted by the partner.
type AffiliatePayout struct {
	ID                int64        `json:"id" gorm:"primaryKey;autoIncrement"`
	AffiliateID       int64        `json:"affiliate_id" gorm:"not null"`
	Affiliate         *Affiliate   `json:"affiliate,omitempty" gorm:"foreignKey:AffiliateID"`
	Amount            float64      `json:"amount"`
	Method            PayoutMethod `json:"method" gorm:"type:varchar(20);default:'BANK'"`
	// Bank fields
	BankName          string `json:"bank_name"`
	BankAccountNumber string `json:"bank_account_number"`
	BankAccountName   string `json:"bank_account_name"`
	// E-Wallet fields
	EwalletProvider string `json:"ewallet_provider"`
	EwalletNumber   string `json:"ewallet_number"`
	// Status tracking
	Status          PayoutStatus `json:"status" gorm:"default:'PENDING'"`
	AdminNotes      string       `json:"admin_notes"`
	ReferenceNumber string       `json:"reference_number"` // Transfer ref from admin
	IsStoreCredit   bool         `json:"is_store_credit" gorm:"default:false"`
	ProcessedAt     *time.Time   `json:"processed_at"`
	CreatedAt       time.Time    `json:"created_at"`
	UpdatedAt       time.Time    `json:"updated_at"`
}

// AffiliateDailyStat is used for analytics aggregation (read-only, not a GORM model).
type AffiliateDailyStat struct {
	Date             string  `json:"date"`
	Clicks           int64   `json:"clicks"`
	Conversions      int64   `json:"conversions"`
	CommissionEarned float64 `json:"commission_earned"`
}
