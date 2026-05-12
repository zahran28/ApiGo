package postgres

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"zaza/internal/domain/entity"
	"zaza/internal/domain/repository"
)

type addressRepository struct {
	db *gorm.DB
}

// NewAddressRepository creates a new instance of AddressRepository using GORM.
func NewAddressRepository(db *gorm.DB) repository.AddressRepository {
	return &addressRepository{db: db}
}

func (r *addressRepository) Create(ctx context.Context, address *entity.Address) error {
	return r.db.WithContext(ctx).Create(address).Error
}

func (r *addressRepository) FindByID(ctx context.Context, id int64) (*entity.Address, error) {
	var address entity.Address
	err := r.db.WithContext(ctx).First(&address, id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil // Return nil, nil to indicate not found clearly, or let usecase handle it.
		}
		return nil, err
	}
	return &address, nil
}

func (r *addressRepository) FindByUserID(ctx context.Context, userID int64) ([]entity.Address, error) {
	var addresses []entity.Address
	err := r.db.WithContext(ctx).Where("user_id = ?", userID).Order("is_primary DESC, created_at DESC").Find(&addresses).Error
	if err != nil {
		return nil, err
	}
	return addresses, nil
}

func (r *addressRepository) FindIdentical(ctx context.Context, userID int64, address *entity.Address) (*entity.Address, error) {
	var match entity.Address
	err := r.db.WithContext(ctx).
		Where("user_id = ? AND recipient = ? AND phone = ? AND address_line1 = ? AND area_id = ?",
			userID, address.Recipient, address.Phone, address.AddressLine1, address.AreaID).
		First(&match).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &match, nil
}

func (r *addressRepository) Update(ctx context.Context, address *entity.Address) error {
	return r.db.WithContext(ctx).Save(address).Error
}

func (r *addressRepository) Delete(ctx context.Context, id int64) error {
	// Soft delete since address embeds gorm.DeletedAt
	return r.db.WithContext(ctx).Delete(&entity.Address{}, id).Error
}

func (r *addressRepository) SetPrimary(ctx context.Context, userID, addressID int64) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Reset all user addresses to not primary
		if err := tx.Model(&entity.Address{}).Where("user_id = ?", userID).Update("is_primary", false).Error; err != nil {
			return err
		}
		// Set the selected one to primary
		if err := tx.Model(&entity.Address{}).Where("id = ? AND user_id = ?", addressID, userID).Update("is_primary", true).Error; err != nil {
			return err
		}
		return nil
	})
}

func (r *addressRepository) Count(ctx context.Context, userID int64) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&entity.Address{}).Where("user_id = ?", userID).Count(&count).Error
	return count, err
}

func (r *addressRepository) GetDefault(ctx context.Context, userID int64) (*entity.Address, error) {
	var address entity.Address
	err := r.db.WithContext(ctx).Where("user_id = ?", userID).Order("is_primary DESC, created_at DESC").First(&address).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &address, nil
}
