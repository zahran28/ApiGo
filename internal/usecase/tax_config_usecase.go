package usecase

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/google/uuid"
	"zaza/internal/domain/entity"
	"zaza/internal/domain/repository"
	domainUsecase "zaza/internal/domain/usecase"
	"zaza/internal/pkg/apperror"
)

type taxConfigUsecase struct {
	repo repository.TaxConfigRepository
}

func NewTaxConfigUsecase(repo repository.TaxConfigRepository) domainUsecase.TaxConfigUsecase {
	return &taxConfigUsecase{repo: repo}
}

func (u *taxConfigUsecase) GetAllTaxes(ctx context.Context, onlyActive bool) ([]entity.TaxConfig, error) {
	return u.repo.FindAll(ctx, onlyActive)
}

func (u *taxConfigUsecase) GetTaxByID(ctx context.Context, id uuid.UUID) (*entity.TaxConfig, error) {
	tax, err := u.repo.FindByID(ctx, id)
	if err != nil {
		return nil, apperror.Wrap(http.StatusInternalServerError, "INTERNAL_ERROR", "failed to find tax", err)
	}
	if tax == nil {
		return nil, apperror.New(http.StatusNotFound, "NOT_FOUND", "tax config not found")
	}
	return tax, nil
}

func (u *taxConfigUsecase) CreateTax(ctx context.Context, req *domainUsecase.TaxConfigDTO) (*entity.TaxConfig, error) {
	var catIDs, prodIDs []byte
	var err error

	if req.CategoryIDs != nil {
		catIDs, err = json.Marshal(req.CategoryIDs)
		if err != nil {
			return nil, apperror.Wrap(http.StatusBadRequest, "BAD_REQUEST", "invalid category_ids", err)
		}
	} else {
		catIDs = []byte("[]")
	}

	if req.ProductIDs != nil {
		prodIDs, err = json.Marshal(req.ProductIDs)
		if err != nil {
			return nil, apperror.Wrap(http.StatusBadRequest, "BAD_REQUEST", "invalid product_ids", err)
		}
	} else {
		prodIDs = []byte("[]")
	}

	config := &entity.TaxConfig{
		Name:        req.Name,
		Rate:        req.Rate,
		IsActive:    req.IsActive,
		ApplyTo:     req.ApplyTo,
		CategoryIDs: catIDs,
		ProductIDs:  prodIDs,
	}

	if err := u.repo.Create(ctx, config); err != nil {
		return nil, apperror.Wrap(http.StatusInternalServerError, "INTERNAL_ERROR", "failed to create tax config", err)
	}

	return config, nil
}

func (u *taxConfigUsecase) UpdateTax(ctx context.Context, id uuid.UUID, req *domainUsecase.TaxConfigDTO) (*entity.TaxConfig, error) {
	existing, err := u.GetTaxByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if req.CategoryIDs != nil {
		catIDs, err := json.Marshal(req.CategoryIDs)
		if err != nil {
			return nil, apperror.Wrap(http.StatusBadRequest, "BAD_REQUEST", "invalid category_ids", err)
		}
		existing.CategoryIDs = catIDs
	}
	
	if req.ProductIDs != nil {
		prodIDs, err := json.Marshal(req.ProductIDs)
		if err != nil {
			return nil, apperror.Wrap(http.StatusBadRequest, "BAD_REQUEST", "invalid product_ids", err)
		}
		existing.ProductIDs = prodIDs
	}

	existing.Name = req.Name
	existing.Rate = req.Rate
	existing.IsActive = req.IsActive
	existing.ApplyTo = req.ApplyTo

	if err := u.repo.Update(ctx, existing); err != nil {
		return nil, apperror.Wrap(http.StatusInternalServerError, "INTERNAL_ERROR", "failed to update tax config", err)
	}

	return existing, nil
}

func (u *taxConfigUsecase) DeleteTax(ctx context.Context, id uuid.UUID) error {
	existing, err := u.GetTaxByID(ctx, id)
	if err != nil {
		return err
	}
	if err := u.repo.Delete(ctx, existing.ID); err != nil {
		return apperror.Wrap(http.StatusInternalServerError, "INTERNAL_ERROR", "failed to delete tax config", err)
	}
	return nil
}

func (u *taxConfigUsecase) ToggleTaxStatus(ctx context.Context, id uuid.UUID) (*entity.TaxConfig, error) {
	existing, err := u.GetTaxByID(ctx, id)
	if err != nil {
		return nil, err
	}
	existing.IsActive = !existing.IsActive
	if err := u.repo.Update(ctx, existing); err != nil {
		return nil, apperror.Wrap(http.StatusInternalServerError, "INTERNAL_ERROR", "failed to toggle tax status", err)
	}
	return existing, nil
}
