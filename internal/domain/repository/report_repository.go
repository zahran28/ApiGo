package repository

import (
	"context"
	"time"

	"zaza/internal/domain/entity"
)

// ReportRepository defines the contract for analytics-related database queries.
type ReportRepository interface {
	// GetSalesTrend returns daily aggregated sales data for a given date range.
	GetSalesTrend(ctx context.Context, from, to time.Time) ([]entity.SalesReport, error)

	// GetStockSummary returns stock-level distribution across all active products.
	GetStockSummary(ctx context.Context, lowStockThreshold int) (*entity.StockReport, error)

	// GetTopProducts returns top-selling products within a date range.
	GetTopProducts(ctx context.Context, from, to time.Time, limit int) ([]TopProductRow, error)

	// GetRevenueByCategory returns revenue breakdown per category in the given period.
	GetRevenueByCategory(ctx context.Context, from, to time.Time) ([]CategoryRevenueRow, error)
}

// TopProductRow is a flat row returned by the top-products aggregation query.
type TopProductRow struct {
	ProductID   string  `json:"product_id"`
	ProductName string  `json:"product_name"`
	TotalQty    int     `json:"total_qty"`
	TotalSales  float64 `json:"total_sales"`
}

// CategoryRevenueRow is a flat row returned by the revenue-by-category query.
type CategoryRevenueRow struct {
	CategoryID   string  `json:"category_id"`
	CategoryName string  `json:"category_name"`
	TotalSales   float64 `json:"total_sales"`
	OrderCount   int64   `json:"order_count"`
}
