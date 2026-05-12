package usecase

import (
	"context"
)

// ============================================================
// REQUEST DTOs
// ============================================================

type CreatePlayerRequest struct {
	Name        string `json:"name" validate:"required"`
	Position    string `json:"position"`
	SquadNumber int    `json:"squad_number"`
	PhotoURL    string `json:"photo_url"`
	IsActive    bool   `json:"is_active"`
}

// ============================================================
// RESPONSE DTOs
// ============================================================

type PlayerResponse struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Position    string `json:"position"`
	SquadNumber int    `json:"squad_number"`
	PhotoURL    string `json:"photo_url"`
	Slug        string `json:"slug"`
}

// ============================================================
// USECASE INTERFACE
// ============================================================

type PlayerUsecase interface {
	Create(ctx context.Context, req *CreatePlayerRequest) error
	GetAllActive(ctx context.Context) ([]PlayerResponse, error)
	GetAll(ctx context.Context) ([]PlayerResponse, error)
}
