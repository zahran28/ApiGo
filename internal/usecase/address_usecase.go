package usecase

import (
	"context"
	"fmt"

	"zaza/internal/domain/entity"
	"zaza/internal/domain/repository"
	domainUsecase "zaza/internal/domain/usecase"
)

type addressUsecase struct {
	addrRepo repository.AddressRepository
}

func NewAddressUsecase(addrRepo repository.AddressRepository) domainUsecase.AddressUsecase {
	return &addressUsecase{
		addrRepo: addrRepo,
	}
}

func (u *addressUsecase) CreateAddress(ctx context.Context, userID int64, req *entity.Address) (*entity.Address, error) {
	req.UserID = userID
	
	// If it's the first address, default it to primary
	addrs, err := u.addrRepo.FindByUserID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch user addresses: %w", err)
	}

	if len(addrs) == 0 {
		req.IsPrimary = true
	}

	if err := u.addrRepo.Create(ctx, req); err != nil {
		return nil, fmt.Errorf("failed to create address: %w", err)
	}

	if req.IsPrimary && len(addrs) > 0 {
		// Update others to not primary
		_ = u.addrRepo.SetPrimary(ctx, userID, req.ID)
	}

	return req, nil
}

func (u *addressUsecase) GetAddressByID(ctx context.Context, userID int64, addressID int64) (*entity.Address, error) {
	addr, err := u.addrRepo.FindByID(ctx, addressID)
	if err != nil {
		return nil, fmt.Errorf("failed to find address: %w", err)
	}
	if addr == nil || addr.UserID != userID {
		return nil, fmt.Errorf("address not found or unauthorized")
	}
	return addr, nil
}

func (u *addressUsecase) GetAddressList(ctx context.Context, userID int64) ([]entity.Address, error) {
	addrs, err := u.addrRepo.FindByUserID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get addresses: %w", err)
	}
	return addrs, nil
}

func (u *addressUsecase) UpdateAddress(ctx context.Context, userID int64, addressID int64, req *entity.Address) (*entity.Address, error) {
	existing, err := u.GetAddressByID(ctx, userID, addressID)
	if err != nil {
		return nil, err
	}

	existing.Title = req.Title
	existing.Recipient = req.Recipient
	existing.Phone = req.Phone
	existing.AddressLine1 = req.AddressLine1
	existing.AddressLine2 = req.AddressLine2
	existing.ProvinceID = req.ProvinceID
	existing.Province = req.Province
	existing.CityID = req.CityID
	existing.City = req.City
	existing.SubdistrictID = req.SubdistrictID
	existing.Subdistrict = req.Subdistrict
	existing.PostalCode = req.PostalCode

	if err := u.addrRepo.Update(ctx, existing); err != nil {
		return nil, fmt.Errorf("failed to update address: %w", err)
	}

	if req.IsPrimary && !existing.IsPrimary {
		_ = u.addrRepo.SetPrimary(ctx, userID, existing.ID)
		existing.IsPrimary = true
	}

	return existing, nil
}

func (u *addressUsecase) DeleteAddress(ctx context.Context, userID int64, addressID int64) error {
	_, err := u.GetAddressByID(ctx, userID, addressID)
	if err != nil {
		return err
	}
	if err := u.addrRepo.Delete(ctx, addressID); err != nil {
		return fmt.Errorf("failed to delete address: %w", err)
	}
	return nil
}

func (u *addressUsecase) SetPrimaryAddress(ctx context.Context, userID int64, addressID int64) error {
	_, err := u.GetAddressByID(ctx, userID, addressID)
	if err != nil {
		return err
	}
	if err := u.addrRepo.SetPrimary(ctx, userID, addressID); err != nil {
		return fmt.Errorf("failed to set primary address: %w", err)
	}
	return nil
}
