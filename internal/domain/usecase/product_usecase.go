package usecase

import (
	"context"
	"zaza/internal/domain/entity"
)

// ============================================================
// REQUEST DTOs
// ============================================================

type CreateProductRequest struct {
	CategoryID      string  `json:"category_id"`
	SKU             string  `json:"sku" validate:"omitempty"`
	Name            string  `json:"name" validate:"required,min=3,max=200"`
	Description     string  `json:"description" validate:"omitempty"`
	Price           float64 `json:"price" validate:"required,gt=0,lt=1000000000"`
	OriginalPrice   float64 `json:"original_price" validate:"lt=1000000000"`
	DiscountStartAt string  `json:"discount_start_at"`
	DiscountEndAt   string  `json:"discount_end_at"`
	Stock           int     `json:"stock" validate:"required,gte=0"`
	Attributes      string  `json:"attributes"` // JSON string
	Images          string  `json:"images"`     // JSON string
	IsActive        bool    `json:"is_active"`
	MetaTitle       string  `json:"meta_title"`
	MetaDescription string  `json:"meta_description"`
	Badge           string  `json:"badge"`
	Weight          int     `json:"weight"`
}

type UpdateProductRequest struct {
	CategoryID      string  `json:"category_id"`
	SKU             string  `json:"sku"`
	Name            string  `json:"name"`
	Description     string  `json:"description"`
	Price           float64 `json:"price" validate:"omitempty,gt=0,lt=1000000000"`
	OriginalPrice   float64 `json:"original_price" validate:"omitempty,lt=1000000000"`
	DiscountStartAt string  `json:"discount_start_at"`
	DiscountEndAt   string  `json:"discount_end_at"`
	Stock           int     `json:"stock"`
	Attributes      string  `json:"attributes"`
	Images          string  `json:"images"`
	IsActive        bool    `json:"is_active"`
	MetaTitle       string  `json:"meta_title"`
	MetaDescription string  `json:"meta_description"`
	Badge           string  `json:"badge"`
	Weight          int     `json:"weight"`
}

type CreateCategoryRequest struct {
	Name            string `json:"name" validate:"required,min=2,max=100"`
	Description     string `json:"description"`
	MetaTitle       string `json:"meta_title"`
	MetaDescription string `json:"meta_description"`
	IsFeatured      bool   `json:"is_featured"`
}

type UpdateCategoryRequest struct {
	Name            string `json:"name" validate:"required,min=2,max=100"`
	Description     string `json:"description"`
	MetaTitle       string `json:"meta_title"`
	MetaDescription string `json:"meta_description"`
	IsFeatured      bool   `json:"is_featured"`
}

type SearchProductParams struct {
	Query           string  `json:"q"`
	CategoryID      string  `json:"category_id"`
	MinPrice        float64 `json:"min_price"`
	MaxPrice        float64 `json:"max_price"`
	SortBy          string  `json:"sort_by"`
	Page            int     `json:"page"`
	Limit           int     `json:"limit"`
	Status          string  `json:"status"` // "all", "active", "inactive"
}

// ============================================================
// RESPONSE DTOs
// ============================================================

type ProductResponse struct {
	ID              string  `json:"id"`
	Name            string  `json:"name"`
	Slug            string  `json:"slug"`
	SKU             string  `json:"sku"`
	Description     string  `json:"description"`
	Price           float64 `json:"price"`
	OriginalPrice   float64 `json:"original_price"`
	Stock           int     `json:"stock"`
	CategoryName    string  `json:"category_name,omitempty"`
	IsActive        bool    `json:"is_active"`
	MetaTitle       string  `json:"meta_title"`
	MetaDescription string  `json:"meta_description"`
	Badge           string  `json:"badge"`
	CreatedAt       string  `json:"created_at"`
}

type CategoryResponse struct {
	ID              string `json:"id"`
	Name            string `json:"name"`
	Slug            string `json:"slug"`
	Description     string `json:"description"`
	MetaTitle       string `json:"meta_title"`
	MetaDescription string `json:"meta_description"`
	IsFeatured      bool   `json:"is_featured"`
}

type AdjustStockRequest struct {
	ProductID string `json:"product_id" validate:"required"`
	Size      string `json:"size"`                        // Optional: specific size to adjust
	Amount    int    `json:"amount" validate:"required"` // Can be negative for removal
	Reason    string `json:"reason" validate:"required"` // e.g., "restock", "damage", "loss"
}

// ============================================================
// USECASE INTERFACE
// ============================================================

type ProductUsecase interface {
	CreateCategory(ctx context.Context, req *CreateCategoryRequest) error
	GetCategories(ctx context.Context) ([]entity.Category, error)
	CreateProduct(ctx context.Context, req *CreateProductRequest) error
	GetProductBySlug(ctx context.Context, slug string) (*entity.Product, error)
	SearchProducts(ctx context.Context, params SearchProductParams) ([]entity.Product, int64, error)
	UpdateProduct(ctx context.Context, id string, req *UpdateProductRequest) error
	ToggleProductStatus(ctx context.Context, id string) error
	UpdateCategory(ctx context.Context, id string, req *UpdateCategoryRequest) error
	DeleteCategory(ctx context.Context, id string) error
	GetSuggestions(ctx context.Context, query string) ([]string, error)
	AdjustStock(ctx context.Context, req *AdjustStockRequest) error
}
