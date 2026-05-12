package postgres

import (
	"context"
	"database/sql"
	"time"

	"zaza/internal/domain/entity"
	"zaza/internal/domain/repository"
)

type reportRepository struct {
	db *sql.DB
}

// NewReportRepository creates a new ReportRepository backed by PostgreSQL.
func NewReportRepository(db *sql.DB) repository.ReportRepository {
	return &reportRepository{db: db}
}

// GetSalesTrend returns daily aggregated sales for orders in paid statuses.
func (r *reportRepository) GetSalesTrend(ctx context.Context, from, to time.Time) ([]entity.SalesReport, error) {
	query := `
		SELECT
			DATE(created_at) AS sale_date,
			COUNT(*) AS total_orders,
			COALESCE(SUM(grand_total), 0) AS total_sales
		FROM orders
		WHERE status IN ('ORDER','PACKING','READY_FOR_PICKUP','DELIVERY','DONE')
		  AND created_at >= $1
		  AND created_at < $2
		GROUP BY DATE(created_at)
		ORDER BY sale_date ASC
	`

	rows, err := r.db.QueryContext(ctx, query, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []entity.SalesReport
	for rows.Next() {
		var sr entity.SalesReport
		if err := rows.Scan(&sr.Date, &sr.TotalOrders, &sr.TotalSales); err != nil {
			return nil, err
		}
		results = append(results, sr)
	}
	return results, rows.Err()
}

// GetStockSummary counts products by stock level buckets.
func (r *reportRepository) GetStockSummary(ctx context.Context, lowStockThreshold int) (*entity.StockReport, error) {
	query := `
		SELECT
			COUNT(*) AS total_products,
			COUNT(*) FILTER (WHERE stock > $1) AS in_stock,
			COUNT(*) FILTER (WHERE stock > 0 AND stock <= $1) AS low_stock,
			COUNT(*) FILTER (WHERE stock = 0) AS out_of_stock
		FROM products
		WHERE is_active = true AND deleted_at IS NULL
	`

	var report entity.StockReport
	err := r.db.QueryRowContext(ctx, query, lowStockThreshold).Scan(
		&report.TotalProducts,
		&report.InStock,
		&report.LowStock,
		&report.OutOfStock,
	)
	if err != nil {
		return nil, err
	}
	return &report, nil
}

// GetTopProducts returns the top N products by quantity sold within a date range.
func (r *reportRepository) GetTopProducts(ctx context.Context, from, to time.Time, limit int) ([]repository.TopProductRow, error) {
	query := `
		SELECT
			oi.product_id,
			oi.product_name,
			SUM(oi.quantity) AS total_qty,
			SUM(oi.subtotal) AS total_sales
		FROM order_items oi
		JOIN orders o ON o.id = oi.order_id
		WHERE o.status IN ('ORDER','PACKING','READY_FOR_PICKUP','DELIVERY','DONE')
		  AND o.created_at >= $1
		  AND o.created_at < $2
		GROUP BY oi.product_id, oi.product_name
		ORDER BY total_qty DESC
		LIMIT $3
	`

	rows, err := r.db.QueryContext(ctx, query, from, to, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []repository.TopProductRow
	for rows.Next() {
		var row repository.TopProductRow
		if err := rows.Scan(&row.ProductID, &row.ProductName, &row.TotalQty, &row.TotalSales); err != nil {
			return nil, err
		}
		results = append(results, row)
	}
	return results, rows.Err()
}

// GetRevenueByCategory returns revenue grouped by product category.
func (r *reportRepository) GetRevenueByCategory(ctx context.Context, from, to time.Time) ([]repository.CategoryRevenueRow, error) {
	query := `
		SELECT
			COALESCE(c.id::text, 'uncategorized') AS category_id,
			COALESCE(c.name, 'Uncategorized') AS category_name,
			SUM(oi.subtotal) AS total_sales,
			COUNT(DISTINCT o.id) AS order_count
		FROM order_items oi
		JOIN orders o ON o.id = oi.order_id
		LEFT JOIN products p ON p.id = oi.product_id
		LEFT JOIN categories c ON c.id = p.category_id
		WHERE o.status IN ('ORDER','PACKING','READY_FOR_PICKUP','DELIVERY','DONE')
		  AND o.created_at >= $1
		  AND o.created_at < $2
		GROUP BY c.id, c.name
		ORDER BY total_sales DESC
	`

	rows, err := r.db.QueryContext(ctx, query, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []repository.CategoryRevenueRow
	for rows.Next() {
		var row repository.CategoryRevenueRow
		if err := rows.Scan(&row.CategoryID, &row.CategoryName, &row.TotalSales, &row.OrderCount); err != nil {
			return nil, err
		}
		results = append(results, row)
	}
	return results, rows.Err()
}
