package usecase

import (
	"context"
	"strings"

	"zaza/internal/domain/entity"
	"zaza/internal/domain/repository"
	"zaza/internal/domain/usecase"
	"zaza/internal/pkg/apperror"

	"github.com/gosimple/slug"
)

type playerUsecase struct {
	repo repository.PlayerRepository
}

// NewPlayerUsecase membuat instance baru playerUsecase.
func NewPlayerUsecase(repo repository.PlayerRepository) usecase.PlayerUsecase {
	return &playerUsecase{repo: repo}
}

func (u *playerUsecase) Create(ctx context.Context, req *usecase.CreatePlayerRequest) error {
	if strings.TrimSpace(req.Name) == "" {
		return apperror.WithMessage(apperror.ErrBadRequest, "nama pemain wajib diisi")
	}

	p := &entity.Player{
		Name:        req.Name,
		Position:    req.Position,
		SquadNumber: req.SquadNumber,
		PhotoURL:    req.PhotoURL,
		Slug:        slug.Make(req.Name),
		IsActive:    req.IsActive,
	}

	if err := u.repo.Create(ctx, p); err != nil {
		return apperror.WithMessage(apperror.ErrInternalServer, "gagal mendaftarkan pemain")
	}
	return nil
}

func (u *playerUsecase) GetAllActive(ctx context.Context) ([]usecase.PlayerResponse, error) {
	players, err := u.repo.GetAllActive(ctx)
	if err != nil {
		return nil, apperror.WithMessage(apperror.ErrInternalServer, "gagal mengambil data pemain")
	}
	return u.mapToResponses(players), nil
}

func (u *playerUsecase) GetAll(ctx context.Context) ([]usecase.PlayerResponse, error) {
	players, err := u.repo.GetAll(ctx)
	if err != nil {
		return nil, apperror.WithMessage(apperror.ErrInternalServer, "gagal mengambil semua data pemain")
	}
	return u.mapToResponses(players), nil
}

func (u *playerUsecase) mapToResponses(players []entity.Player) []usecase.PlayerResponse {
	res := make([]usecase.PlayerResponse, 0, len(players))
	for _, p := range players {
		res = append(res, usecase.PlayerResponse{
			ID:          p.ID.String(),
			Name:        p.Name,
			Position:    p.Position,
			SquadNumber: p.SquadNumber,
			PhotoURL:    p.PhotoURL,
			Slug:        p.Slug,
		})
	}
	return res
}
