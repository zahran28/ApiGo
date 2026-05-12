package usecase

import (
	"context"

	"github.com/google/uuid"
	"zaza/internal/domain/entity"
	"zaza/internal/domain/repository"
	"zaza/internal/domain/usecase"
	"zaza/internal/pkg/apperror"
)

type wishlistUsecase struct {
	repo repository.WishlistRepository
}

// NewWishlistUsecase membuat instance baru wishlistUsecase.
func NewWishlistUsecase(repo repository.WishlistRepository) usecase.WishlistUsecase {
	return &wishlistUsecase{repo: repo}
}

func (u *wishlistUsecase) GetWishlist(ctx context.Context, userID int64) ([]entity.WishlistItem, error) {
	items, err := u.repo.GetByUserID(ctx, userID)
	if err != nil {
		return nil, apperror.WithMessage(apperror.ErrInternalServer, "gagal mengambil wishlist")
	}
	return items, nil
}

func (u *wishlistUsecase) AddToWishlist(ctx context.Context, userID int64, productIDStr string) error {
	productID, err := uuid.Parse(productIDStr)
	if err != nil {
		return apperror.WithMessage(apperror.ErrBadRequest, "format product_id tidak valid")
	}

	exists, err := u.repo.Exists(ctx, userID, productID)
	if err != nil {
		return apperror.WithMessage(apperror.ErrInternalServer, "gagal memeriksa wishlist")
	}
	if exists {
		return apperror.WithMessage(apperror.ErrConflict, "produk sudah ada di wishlist Anda")
	}

	if err := u.repo.Add(ctx, userID, productID); err != nil {
		return apperror.WithMessage(apperror.ErrInternalServer, "gagal menambahkan ke wishlist")
	}
	return nil
}

func (u *wishlistUsecase) RemoveFromWishlist(ctx context.Context, userID int64, productIDStr string) error {
	productID, err := uuid.Parse(productIDStr)
	if err != nil {
		return apperror.WithMessage(apperror.ErrBadRequest, "format product_id tidak valid")
	}

	if err := u.repo.Remove(ctx, userID, productID); err != nil {
		return apperror.WithMessage(apperror.ErrInternalServer, "gagal menghapus dari wishlist")
	}
	return nil
}
