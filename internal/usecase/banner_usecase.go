package usecase

import (
	"context"
	"strings"

	"zaza/internal/domain/entity"
	"zaza/internal/domain/repository"
	"zaza/internal/domain/usecase"
	"zaza/internal/pkg/apperror"

	"github.com/google/uuid"
)

type bannerUsecase struct {
	repo repository.BannerRepository
}

// NewBannerUsecase membuat instance baru bannerUsecase.
func NewBannerUsecase(repo repository.BannerRepository) usecase.BannerUsecase {
	return &bannerUsecase{repo: repo}
}

func (u *bannerUsecase) Create(ctx context.Context, req *usecase.CreateBannerRequest) error {
	if strings.TrimSpace(req.Title) == "" || strings.TrimSpace(req.ImageURL) == "" {
		return apperror.WithMessage(apperror.ErrBadRequest, "judul dan URL gambar wajib diisi")
	}

	b := &entity.Banner{
		Title:     req.Title,
		Subtitle:  req.Subtitle,
		ImageURL:  req.ImageURL,
		LinkURL:   req.LinkURL,
		Position:  req.Position,
		IsActive:  req.IsActive,
		SortOrder: req.SortOrder,
	}

	if err := u.repo.Create(ctx, b); err != nil {
		return apperror.WithMessage(apperror.ErrInternalServer, "gagal membuat banner")
	}
	return nil
}

func (u *bannerUsecase) Update(ctx context.Context, id string, req *usecase.CreateBannerRequest) error {
	idUUID, err := uuid.Parse(id)
	if err != nil {
		return apperror.WithMessage(apperror.ErrBadRequest, "ID banner tidak valid")
	}

	b := &entity.Banner{
		ID:        idUUID,
		Title:     req.Title,
		Subtitle:  req.Subtitle,
		ImageURL:  req.ImageURL,
		LinkURL:   req.LinkURL,
		Position:  req.Position,
		IsActive:  req.IsActive,
		SortOrder: req.SortOrder,
	}

	if err := u.repo.Update(ctx, b); err != nil {
		return apperror.WithMessage(apperror.ErrInternalServer, "gagal mengupdate banner")
	}
	return nil
}

func (u *bannerUsecase) GetActiveByPosition(ctx context.Context, position string) ([]usecase.BannerResponse, error) {
	banners, err := u.repo.GetActive(ctx, position)
	if err != nil {
		return nil, apperror.WithMessage(apperror.ErrInternalServer, "gagal mengambil banner")
	}
	return u.mapToResponses(banners), nil
}

func (u *bannerUsecase) GetAll(ctx context.Context) ([]usecase.BannerResponse, error) {
	banners, err := u.repo.GetAll(ctx)
	if err != nil {
		return nil, apperror.WithMessage(apperror.ErrInternalServer, "gagal mengambil semua banner")
	}
	return u.mapToResponses(banners), nil
}

func (u *bannerUsecase) ToggleStatus(ctx context.Context, id string) error {
	if err := u.repo.ToggleStatus(ctx, id); err != nil {
		return apperror.WithMessage(apperror.ErrInternalServer, "gagal mengupdate status banner")
	}
	return nil
}

func (u *bannerUsecase) Delete(ctx context.Context, id string) error {
	if err := u.repo.Delete(ctx, id); err != nil {
		return apperror.WithMessage(apperror.ErrInternalServer, "gagal menghapus banner")
	}
	return nil
}

func (u *bannerUsecase) mapToResponses(banners []entity.Banner) []usecase.BannerResponse {
	res := make([]usecase.BannerResponse, 0, len(banners))
	for _, b := range banners {
		res = append(res, usecase.BannerResponse{
			ID:        b.ID.String(),
			Title:     b.Title,
			Subtitle:  b.Subtitle,
			ImageURL:  b.ImageURL,
			LinkURL:   b.LinkURL,
			Position:  b.Position,
			IsActive:  b.IsActive,
			SortOrder: b.SortOrder,
		})
	}
	return res
}
