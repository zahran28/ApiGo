package repository

import (
	"context"
	"zaza/internal/domain/entity"
)

// SearchRepository defines the contract for our search engine (Elasticsearch).
type SearchRepository interface {
	// IndexProduct adds or updates a product in the search index.
	IndexProduct(ctx context.Context, product *entity.Product) error

	// DeleteProduct removes a product from the search index.
	DeleteProduct(ctx context.Context, id string) error

	// SearchProducts performs a search query against the search engine.
	// Returns a list of product IDs and the total count.
	SearchProducts(ctx context.Context, query string, categoryID string, minPrice, maxPrice float64, limit, offset int) ([]string, int64, error)

	// GetSuggestions returns a list of suggested search terms based on the partial query.
	GetSuggestions(ctx context.Context, query string, limit int) ([]string, error)

	// DeleteIndex completely wipes the search index. Use with caution.
	DeleteIndex(ctx context.Context) error
}
