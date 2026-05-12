package usecase

import (
	"bytes"
	"context"
	"encoding/csv"
	"fmt"
	"net/http"
	"time"

	"zaza/internal/domain/entity"
	"zaza/internal/domain/repository"
	domainUC "zaza/internal/domain/usecase"
	"zaza/internal/pkg/apperror"

	"github.com/redis/go-redis/v9"
	"encoding/json"
	"github.com/xuri/excelize/v2"
)

const defaultLowStockThreshold = 10

type reportUsecase struct {
	reportRepo repository.ReportRepository
	rdb        *redis.Client
}

// NewReportUsecase creates a new report business logic handler.
func NewReportUsecase(reportRepo repository.ReportRepository, rdb *redis.Client) domainUC.ReportUsecase {
	return &reportUsecase{
		reportRepo: reportRepo,
		rdb:        rdb,
	}
}

func (u *reportUsecase) GetSalesTrend(ctx context.Context, from, to time.Time) ([]entity.SalesReport, error) {
	cacheKey := fmt.Sprintf("report:sales_trend:%s:%s", from.Format("20060102"), to.Format("20060102"))
	if cached, err := u.rdb.Get(ctx, cacheKey).Result(); err == nil {
		var data []entity.SalesReport
		if err := json.Unmarshal([]byte(cached), &data); err == nil {
			return data, nil
		}
	}

	data, err := u.reportRepo.GetSalesTrend(ctx, from, to)
	if err != nil {
		fmt.Printf("GetSalesTrend failed: %v\n", err)
		return []entity.SalesReport{}, nil // Return empty slice instead of error
	}

	if jsonData, err := json.Marshal(data); err == nil {
		u.rdb.Set(ctx, cacheKey, jsonData, 5*time.Minute)
	}

	return data, nil
}

func (u *reportUsecase) GetStockSummary(ctx context.Context) (*entity.StockReport, error) {
	cacheKey := "report:stock_summary"
	if cached, err := u.rdb.Get(ctx, cacheKey).Result(); err == nil {
		var data entity.StockReport
		if err := json.Unmarshal([]byte(cached), &data); err == nil {
			return &data, nil
		}
	}

	data, err := u.reportRepo.GetStockSummary(ctx, defaultLowStockThreshold)
	if err != nil {
		return nil, apperror.Wrap(http.StatusInternalServerError, "DATABASE_ERROR", "failed to fetch stock summary", err)
	}

	if jsonData, err := json.Marshal(data); err == nil {
		u.rdb.Set(ctx, cacheKey, jsonData, 5*time.Minute)
	}

	return data, nil
}

func (u *reportUsecase) GetTopProducts(ctx context.Context, from, to time.Time, limit int) ([]repository.TopProductRow, error) {
	if limit <= 0 || limit > 50 {
		limit = 10
	}

	cacheKey := fmt.Sprintf("report:top_products:%s:%s:%d", from.Format("200600102"), to.Format("200600102"), limit)
	if cached, err := u.rdb.Get(ctx, cacheKey).Result(); err == nil {
		var data []repository.TopProductRow
		if err := json.Unmarshal([]byte(cached), &data); err == nil {
			return data, nil
		}
	}

	data, err := u.reportRepo.GetTopProducts(ctx, from, to, limit)
	if err != nil {
		fmt.Printf("GetTopProducts failed: %v\n", err)
		return []repository.TopProductRow{}, nil // Return empty slice
	}

	if jsonData, err := json.Marshal(data); err == nil {
		u.rdb.Set(ctx, cacheKey, jsonData, 5*time.Minute)
	}

	return data, nil
}

func (u *reportUsecase) GetRevenueByCategory(ctx context.Context, from, to time.Time) ([]repository.CategoryRevenueRow, error) {
	cacheKey := fmt.Sprintf("report:revenue_category:%s:%s", from.Format("20060102"), to.Format("20060102"))
	if cached, err := u.rdb.Get(ctx, cacheKey).Result(); err == nil {
		var data []repository.CategoryRevenueRow
		if err := json.Unmarshal([]byte(cached), &data); err == nil {
			return data, nil
		}
	}

	data, err := u.reportRepo.GetRevenueByCategory(ctx, from, to)
	if err != nil {
		fmt.Printf("GetRevenueByCategory failed: %v\n", err)
		return []repository.CategoryRevenueRow{}, nil // Return empty slice
	}

	if jsonData, err := json.Marshal(data); err == nil {
		u.rdb.Set(ctx, cacheKey, jsonData, 5*time.Minute)
	}

	return data, nil
}

// ExportSalesCSV generates CSV bytes for sales data in the given period.
func (u *reportUsecase) ExportSalesCSV(ctx context.Context, from, to time.Time) ([]byte, error) {
	sales, err := u.reportRepo.GetSalesTrend(ctx, from, to)
	if err != nil {
		return nil, apperror.Wrap(http.StatusInternalServerError, "DATABASE_ERROR", "failed to export sales csv", err)
	}

	var buf bytes.Buffer
	w := csv.NewWriter(&buf)

	// BOM for Excel UTF-8 compatibility
	buf.Write([]byte{0xEF, 0xBB, 0xBF})

	// Header
	_ = w.Write([]string{"Tanggal", "Total Order", "Total Penjualan (IDR)"})

	for _, s := range sales {
		_ = w.Write([]string{
			s.Date.Format("2006-01-02"),
			fmt.Sprintf("%d", s.TotalOrders),
			fmt.Sprintf("%.0f", s.TotalSales),
		})
	}

	w.Flush()
	if err := w.Error(); err != nil {
		return nil, apperror.Wrap(http.StatusInternalServerError, "INTERNAL_ERROR", "csv write error", err)
	}
	return buf.Bytes(), nil
}

// ExportSalesExcel generates XLSX bytes for sales data.
func (u *reportUsecase) ExportSalesExcel(ctx context.Context, from, to time.Time) ([]byte, error) {
	sales, err := u.reportRepo.GetSalesTrend(ctx, from, to)
	if err != nil {
		return nil, apperror.Wrap(http.StatusInternalServerError, "DATABASE_ERROR", "failed to fetch sales trend for excel", err)
	}

	topProducts, _ := u.reportRepo.GetTopProducts(ctx, from, to, 20)
	categoryRevenue, _ := u.reportRepo.GetRevenueByCategory(ctx, from, to)
	stockSummary, _ := u.reportRepo.GetStockSummary(ctx, defaultLowStockThreshold)

	f := excelize.NewFile()
	defer f.Close()

	// 1. Sales Trend Sheet
	sheetName := "Penjualan Harian"
	f.SetSheetName("Sheet1", sheetName)
	headers := []string{"Tanggal", "Total Order", "Total Penjualan (IDR)"}
	for i, h := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		f.SetCellValue(sheetName, cell, h)
	}

	for i, s := range sales {
		row := i + 2
		f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), s.Date.Format("2006-01-02"))
		f.SetCellValue(sheetName, fmt.Sprintf("B%d", row), s.TotalOrders)
		f.SetCellValue(sheetName, fmt.Sprintf("C%d", row), s.TotalSales)
	}

	// 2. Top Products
	sheet2 := "Produk Terlaris"
	f.NewSheet(sheet2)
	f.SetCellValue(sheet2, "A1", "Nama Produk")
	f.SetCellValue(sheet2, "B1", "Qty Terjual")
	f.SetCellValue(sheet2, "C1", "Total Penjualan (IDR)")
	for i, p := range topProducts {
		row := i + 2
		f.SetCellValue(sheet2, fmt.Sprintf("A%d", row), p.ProductName)
		f.SetCellValue(sheet2, fmt.Sprintf("B%d", row), p.TotalQty)
		f.SetCellValue(sheet2, fmt.Sprintf("C%d", row), p.TotalSales)
	}

	// 3. Category Revenue
	sheet3 := "Pendapatan per Kategori"
	f.NewSheet(sheet3)
	f.SetCellValue(sheet3, "A1", "Kategori")
	f.SetCellValue(sheet3, "B1", "Total Penjualan (IDR)")
	f.SetCellValue(sheet3, "C1", "Jumlah Order")
	for i, c := range categoryRevenue {
		row := i + 2
		f.SetCellValue(sheet3, fmt.Sprintf("A%d", row), c.CategoryName)
		f.SetCellValue(sheet3, fmt.Sprintf("B%d", row), c.TotalSales)
		f.SetCellValue(sheet3, fmt.Sprintf("C%d", row), c.OrderCount)
	}

	// 4. Stock Summary
	sheet4 := "Ringkasan Stok"
	f.NewSheet(sheet4)
	f.SetCellValue(sheet4, "A1", "Metrik")
	f.SetCellValue(sheet4, "B1", "Jumlah")
	if stockSummary != nil {
		f.SetCellValue(sheet4, "A2", "Total Produk Aktif")
		f.SetCellValue(sheet4, "B2", stockSummary.TotalProducts)
		f.SetCellValue(sheet4, "A3", "Stok Aman")
		f.SetCellValue(sheet4, "B3", stockSummary.InStock)
		f.SetCellValue(sheet4, "A4", "Stok Rendah (<=10)")
		f.SetCellValue(sheet4, "B4", stockSummary.LowStock)
		f.SetCellValue(sheet4, "A5", "Stok Habis")
		f.SetCellValue(sheet4, "B5", stockSummary.OutOfStock)
	}

	// Stylize headers for all sheets
	style, _ := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Bold: true},
		Fill: excelize.Fill{Type: "pattern", Color: []string{"#E0E0E0"}, Pattern: 1},
	})
	sheets := []string{sheetName, sheet2, sheet3, sheet4}
	for _, s := range sheets {
		f.SetCellStyle(s, "A1", "C1", style)
		f.SetColWidth(s, "A", "C", 25)
	}

	var buf bytes.Buffer
	if err := f.Write(&buf); err != nil {
		return nil, apperror.Wrap(http.StatusInternalServerError, "INTERNAL_ERROR", "failed to write excel buffer", err)
	}

	return buf.Bytes(), nil
}
