package usecase

import (
	"context"
	"time"

	"zaza/internal/domain/entity"
	"zaza/internal/domain/repository"
)

// ReportUsecase defines the contract for business logic around analytics.
type ReportUsecase interface {
	// GetSalesTrend returns daily sales aggregation for a date range.
	GetSalesTrend(ctx context.Context, from, to time.Time) ([]entity.SalesReport, error)

	// GetStockSummary returns distribution summary of product stock levels.
	GetStockSummary(ctx context.Context) (*entity.StockReport, error)

	// GetTopProducts returns the best-selling products within a date range.
	GetTopProducts(ctx context.Context, from, to time.Time, limit int) ([]repository.TopProductRow, error)

	// GetRevenueByCategory returns revenue aggregated per product category.
	GetRevenueByCategory(ctx context.Context, from, to time.Time) ([]repository.CategoryRevenueRow, error)

	// ExportSalesCSV generates a CSV byte payload for sales data in the given period.
	ExportSalesCSV(ctx context.Context, from, to time.Time) ([]byte, error)

	// ExportSalesExcel generates an XLSX byte payload for sales data in the given period.
	ExportSalesExcel(ctx context.Context, from, to time.Time) ([]byte, error)
}
