package entity

import (
	"encoding/json"
	"os"
	"time"

	"gorm.io/gorm"
	"zaza/internal/pkg/cipher"
)

// User merepresentasikan entitas pengguna dalam sistem.
type User struct {
	ID            int64      `json:"id" gorm:"primaryKey"`
	Name          string     `json:"name"`
	Phone         *string    `json:"phone,omitempty"`
	Email         string     `json:"email" gorm:"uniqueIndex"`
	Password      *string    `json:"-"`
	Role          string     `json:"role"` // Standard: customer, admin, staff
	GoogleID      *string    `json:"google_id,omitempty" gorm:"uniqueIndex"`
	FacebookID    *string    `json:"facebook_id,omitempty" gorm:"uniqueIndex"`
	AuthProvider  string     `json:"auth_provider"`
	AvatarURL     *string    `json:"avatar_url,omitempty"`
	EmailVerified bool       `json:"email_verified"`
	OTPCode       *string    `json:"-"`
	OTPExpiresAt  *time.Time `json:"-"`
	IsActive           bool       `json:"is_active" gorm:"default:true"`
	DeactivationReason *string    `json:"deactivation_reason,omitempty"`
	DeactivatedBy      *int64     `json:"deactivated_by,omitempty"`
	Permissions        json.RawMessage `json:"permissions,omitempty" gorm:"type:jsonb"`
	TOTPSecret         *string    `json:"-"`
	TOTPEnabled        bool       `json:"totp_enabled" gorm:"default:false"`
	LastActiveAt       *time.Time `json:"last_active_at,omitempty"`
	CreatedAt          time.Time  `json:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at"`
}

func (u *User) BeforeSave(tx *gorm.DB) (err error) {
	key := os.Getenv("PII_MASTER_KEY")
	if key == "" {
		return nil
	}

	if u.Name != "" {
		encName, err := cipher.Encrypt(u.Name, key)
		if err == nil {
			u.Name = encName
		}
	}

	if u.Phone != nil && *u.Phone != "" {
		encPhone, err := cipher.Encrypt(*u.Phone, key)
		if err == nil {
			u.Phone = &encPhone
		}
	}

	return nil
}

func (u *User) AfterFind(tx *gorm.DB) (err error) {
	key := os.Getenv("PII_MASTER_KEY")
	if key == "" {
		return nil
	}

	if u.Name != "" {
		decName, err := cipher.Decrypt(u.Name, key)
		if err == nil {
			u.Name = decName
		}
	}

	if u.Phone != nil && *u.Phone != "" {
		decPhone, err := cipher.Decrypt(*u.Phone, key)
		if err == nil {
			u.Phone = &decPhone
		}
	}

	return nil
}
