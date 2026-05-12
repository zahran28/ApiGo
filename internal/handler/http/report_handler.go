package http

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"

	"zaza/internal/domain/usecase"
	"zaza/internal/middleware"
	"zaza/internal/pkg/apperror"
	"zaza/internal/pkg/response"
)

// ReportHandler handles all analytics and reporting endpoints.
type ReportHandler struct {
	reportUC usecase.ReportUsecase
}

// NewReportHandler creates a new ReportHandler.
func NewReportHandler(reportUC usecase.ReportUsecase) *ReportHandler {
	return &ReportHandler{reportUC: reportUC}
}

// RegisterRoutes mounts all report-related endpoints under the given router.
// All routes are already protected by staffMiddleware upstream.
func (h *ReportHandler) RegisterRoutes(r chi.Router, authMiddleware, adminMiddleware func(http.Handler) http.Handler) {
	r.Use(authMiddleware)
	r.Use(adminMiddleware)
	r.Use(middleware.HasPermission("reports:read"))

	r.Get("/sales-trend", h.GetSalesTrend)
	r.Get("/stock-summary", h.GetStockSummary)
	r.Get("/top-products", h.GetTopProducts)
	r.Get("/revenue-by-category", h.GetRevenueByCategory)
	r.Get("/export/csv", h.ExportSalesCSV)
	r.Get("/export/excel", h.ExportSalesExcel)
}

// parseDateRange extracts "from" and "to" query params.
// Defaults to the last 30 days if not provided.
func parseDateRange(r *http.Request) (time.Time, time.Time) {
	q := r.URL.Query()
	now := time.Now()

	from, err := time.Parse("2006-01-02", q.Get("from"))
	if err != nil {
		from = now.AddDate(0, 0, -30)
	}

	to, err := time.Parse("2006-01-02", q.Get("to"))
	if err != nil {
		to = now
	}
	// Always extend "to" to end of day
	to = to.Add(24*time.Hour - time.Nanosecond)

	return from, to
}

// GetSalesTrend returns daily sales data for charts.
// @Summary Get daily sales trend
// @Tags Reports
// @Param from query string false "Start date (YYYY-MM-DD)"
// @Param to query string false "End date (YYYY-MM-DD)"
// @Success 200 {object} response.Response
// @Router /api/v1/admin/reports/sales-trend [get]
func (h *ReportHandler) GetSalesTrend(w http.ResponseWriter, r *http.Request) {
	from, to := parseDateRange(r)

	data, err := h.reportUC.GetSalesTrend(r.Context(), from, to)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}
	response.OK(w, r, "sales trend retrieved successfully", data)
}

// GetStockSummary returns stock distribution overview.
// @Summary Get stock level summary
// @Tags Reports
// @Success 200 {object} response.Response
// @Router /api/v1/admin/reports/stock-summary [get]
func (h *ReportHandler) GetStockSummary(w http.ResponseWriter, r *http.Request) {
	data, err := h.reportUC.GetStockSummary(r.Context())
	if err != nil {
		response.HandleError(w, r, err)
		return
	}
	response.OK(w, r, "stock summary retrieved successfully", data)
}

// GetTopProducts returns best-selling products.
// @Summary Get top selling products
// @Tags Reports
// @Param from query string false "Start date (YYYY-MM-DD)"
// @Param to query string false "End date (YYYY-MM-DD)"
// @Param limit query int false "Max results (default 10)"
// @Success 200 {object} response.Response
// @Router /api/v1/admin/reports/top-products [get]
func (h *ReportHandler) GetTopProducts(w http.ResponseWriter, r *http.Request) {
	from, to := parseDateRange(r)
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit <= 0 {
		limit = 10
	}

	data, err := h.reportUC.GetTopProducts(r.Context(), from, to, limit)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}
	response.OK(w, r, "top products retrieved successfully", data)
}

// GetRevenueByCategory returns revenue breakdown by category.
// @Summary Get revenue by category
// @Tags Reports
// @Param from query string false "Start date (YYYY-MM-DD)"
// @Param to query string false "End date (YYYY-MM-DD)"
// @Success 200 {object} response.Response
// @Router /api/v1/admin/reports/revenue-by-category [get]
func (h *ReportHandler) GetRevenueByCategory(w http.ResponseWriter, r *http.Request) {
	from, to := parseDateRange(r)

	data, err := h.reportUC.GetRevenueByCategory(r.Context(), from, to)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}
	response.OK(w, r, "revenue by category retrieved successfully", data)
}

// ExportSalesCSV streams a CSV file download of sales data.
// @Summary Export sales data as CSV
// @Tags Reports
// @Param from query string false "Start date (YYYY-MM-DD)"
// @Param to query string false "End date (YYYY-MM-DD)"
// @Produces text/csv
// @Router /api/v1/admin/reports/export/csv [get]
func (h *ReportHandler) ExportSalesCSV(w http.ResponseWriter, r *http.Request) {
	from, to := parseDateRange(r)

	csvBytes, err := h.reportUC.ExportSalesCSV(r.Context(), from, to)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	filename := fmt.Sprintf("laporan_penjualan_%s_%s.csv", from.Format("20060102"), to.Format("20060102"))
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", "attachment; filename="+filename)
	w.Header().Set("Content-Length", strconv.Itoa(len(csvBytes)))
	w.WriteHeader(http.StatusOK)
	w.Write(csvBytes)
}

// ExportSalesExcel streams an Excel file download of sales data.
// @Summary Export sales data as Excel
// @Tags Reports
// @Param from query string false "Start date (YYYY-MM-DD)"
// @Param to query string false "End date (YYYY-MM-DD)"
// @Produces application/vnd.openxmlformats-officedocument.spreadsheetml.sheet
// @Router /api/v1/admin/reports/export/excel [get]
func (h *ReportHandler) ExportSalesExcel(w http.ResponseWriter, r *http.Request) {
	from, to := parseDateRange(r)

	xlsBytes, err := h.reportUC.ExportSalesExcel(r.Context(), from, to)
	if err != nil {
		response.HandleError(w, r, apperror.Wrap(http.StatusInternalServerError, "EXPORT_ERROR", "failed to generate excel report", err))
		return
	}

	filename := fmt.Sprintf("laporan_penjualan_%s_%s.xlsx", from.Format("20060102"), to.Format("20060102"))
	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	w.Header().Set("Content-Disposition", "attachment; filename="+filename)
	w.Header().Set("Content-Length", strconv.Itoa(len(xlsBytes)))
	w.WriteHeader(http.StatusOK)
	w.Write(xlsBytes)
}
