package usecase

import (
	"context"
)

// ============================================================
// REQUEST DTOs
// ============================================================

type CreateBannerRequest struct {
	Title     string `json:"title" validate:"required"`
	Subtitle  string `json:"subtitle"`
	ImageURL  string `json:"image_url" validate:"required"`
	LinkURL   string `json:"link_url"`
	Position  string `json:"position" validate:"required"`
	SortOrder int    `json:"sort_order"`
	IsActive  bool   `json:"is_active"`
}

// ============================================================
// RESPONSE DTOs
// ============================================================

type BannerResponse struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	Subtitle  string `json:"subtitle"`
	ImageURL  string `json:"image_url"`
	LinkURL   string `json:"link_url"`
	Position  string `json:"position"`
	IsActive  bool   `json:"is_active"`
	SortOrder int    `json:"sort_order"`
}

// ============================================================
// USECASE INTERFACE
// ============================================================

type BannerUsecase interface {
	Create(ctx context.Context, req *CreateBannerRequest) error
	GetActiveByPosition(ctx context.Context, position string) ([]BannerResponse, error)
	GetAll(ctx context.Context) ([]BannerResponse, error)
	Update(ctx context.Context, id string, req *CreateBannerRequest) error
	ToggleStatus(ctx context.Context, id string) error
	Delete(ctx context.Context, id string) error
}
