package http

import (
	"encoding/json"
	"net/http"
	"strconv"

	"zaza/internal/domain/usecase"
	"zaza/internal/pkg/apperror"
	"zaza/internal/pkg/response"
	"zaza/internal/pkg/validator"

	"github.com/go-chi/chi/v5"
)

// ProductHandler menangani HTTP request untuk fitur produk dan kategori.
type ProductHandler struct {
	uc usecase.ProductUsecase
}

// NewProductHandler membuat instance baru ProductHandler.
func NewProductHandler(uc usecase.ProductUsecase) *ProductHandler {
	return &ProductHandler{uc: uc}
}

// RegisterRoutes mendaftarkan rute-rute produk ke chi router.
func (h *ProductHandler) RegisterRoutes(r chi.Router, authMiddleware func(http.Handler) http.Handler, adminMiddleware func(http.Handler) http.Handler) {
	r.Route("/catalog/products", func(r chi.Router) {
		// Public
		r.Get("/", h.SearchProducts)
		r.Get("/suggestions", h.GetSuggestions)
		r.Get("/{slug}", h.GetProductBySlug)
	})
}

// CreateCategory memproses pembuatan kategori produk baru (Admin Only).
func (h *ProductHandler) CreateCategory(w http.ResponseWriter, r *http.Request) {
	var req usecase.CreateCategoryRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.HandleError(w, r, apperror.WithMessage(apperror.ErrBadRequest, "Format input tidak valid"))
		return
	}

	// MED-06: Add input validation
	if errs := validator.Validate(req); errs != nil {
		response.ValidationError(w, r, errs)
		return
	}

	if err := h.uc.CreateCategory(r.Context(), &req); err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.Created(w, r, "Category created successfully", nil)
}

// UpdateCategory memproses pembaruan data kategori yang sudah ada (Admin Only).
func (h *ProductHandler) UpdateCategory(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		response.HandleError(w, r, apperror.WithMessage(apperror.ErrBadRequest, "Category ID is required"))
		return
	}

	var req usecase.UpdateCategoryRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.HandleError(w, r, apperror.WithMessage(apperror.ErrBadRequest, "Format input tidak valid"))
		return
	}

	// MED-06: Add input validation
	if errs := validator.Validate(req); errs != nil {
		response.ValidationError(w, r, errs)
		return
	}

	if err := h.uc.UpdateCategory(r.Context(), id, &req); err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.OK(w, r, "Category updated successfully", nil)
}

// CreateProduct membuat produk baru di dalam sistem (Admin Only).
func (h *ProductHandler) CreateProduct(w http.ResponseWriter, r *http.Request) {
	var req usecase.CreateProductRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.HandleError(w, r, apperror.WithMessage(apperror.ErrBadRequest, "Format input tidak valid"))
		return
	}

	// MED-06: Add input validation
	if errs := validator.Validate(req); errs != nil {
		response.ValidationError(w, r, errs)
		return
	}

	if err := h.uc.CreateProduct(r.Context(), &req); err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.Created(w, r, "Product created successfully", nil)
}

// GetAdminProducts mengambil daftar seluruh produk termasuk yang non-aktif (Admin Only).
func (h *ProductHandler) GetAdminProducts(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	limit, _ := strconv.Atoi(query.Get("limit"))
	page, _ := strconv.Atoi(query.Get("page"))

	params := usecase.SearchProductParams{
		Query:      query.Get("q"),
		CategoryID: query.Get("category_id"),
		Page:       page,
		Limit:      limit,
		Status:     query.Get("status"), // "active", "inactive", "all"
	}

	if params.Status == "" {
		params.Status = "all"
	}

	products, total, err := h.uc.SearchProducts(r.Context(), params)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	meta := &response.Meta{Page: params.Page, Limit: params.Limit, Total: total}
	response.OKList(w, r, products, meta)
}

// GetCategories mengambil seluruh daftar kategori produk yang tersedia.
func (h *ProductHandler) GetCategories(w http.ResponseWriter, r *http.Request) {
	categories, err := h.uc.GetCategories(r.Context())
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.OK(w, r, "Categories retrieved successfully", categories)
}

// SearchProducts melakukan pencarian produk berdasarkan filter (Public).
func (h *ProductHandler) SearchProducts(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	page, _ := strconv.Atoi(query.Get("page"))
	limit, _ := strconv.Atoi(query.Get("limit"))
	minPrice, _ := strconv.ParseFloat(query.Get("min_price"), 64)
	maxPrice, _ := strconv.ParseFloat(query.Get("max_price"), 64)

	params := usecase.SearchProductParams{
		Query:      query.Get("q"),
		CategoryID: query.Get("category_id"),
		MinPrice:   minPrice,
		MaxPrice:   maxPrice,
		SortBy:     query.Get("sort_by"),
		Page:       page,
		Limit:      limit,
	}

	products, total, err := h.uc.SearchProducts(r.Context(), params)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	meta := &response.Meta{Page: params.Page, Limit: params.Limit, Total: total}
	response.OKList(w, r, products, meta)
}

// GetSuggestions memberikan rekomendasi pencarian produk berbasis teks partial (Autocomplete).
func (h *ProductHandler) GetSuggestions(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("q")
	if query == "" {
		response.OK(w, r, "Suggestions retrieved successfully", []string{})
		return
	}

	suggestions, err := h.uc.GetSuggestions(r.Context(), query)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.OK(w, r, "Suggestions retrieved successfully", suggestions)
}

// GetProductBySlug mengambil detail produk berdasarkan slug URL (Public).
func (h *ProductHandler) GetProductBySlug(w http.ResponseWriter, r *http.Request) {
	slug := chi.URLParam(r, "slug")
	if slug == "" {
		response.HandleError(w, r, apperror.WithMessage(apperror.ErrBadRequest, "Slug is required"))
		return
	}

	product, err := h.uc.GetProductBySlug(r.Context(), slug)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	// Schema.org mapping and discount info
	isDiscountActive := product.OriginalPrice > product.Price
	
	finalData := map[string]interface{}{
		"product": product,
		"discount_info": map[string]interface{}{
			"is_active":      isDiscountActive,
			"savings_amount": product.OriginalPrice - product.Price,
			"start_at":       product.DiscountStartAt,
			"end_at":         product.DiscountEndAt,
		},
		"seo_schema": map[string]interface{}{
			"@context":    "https://schema.org/",
			"@type":       "Product",
			"name":        product.Name,
			"description": product.MetaDescription,
			"sku":         product.SKU,
			"offers": map[string]interface{}{
				"@type":           "Offer",
				"price":           product.Price,
				"priceCurrency":   "IDR",
				"availability":    "https://schema.org/InStock",
				"priceValidUntil": product.DiscountEndAt,
			},
		},
	}

	response.OK(w, r, "Product details retrieved successfully", finalData)
}

// UpdateProduct memperbarui data produk yang sudah ada (Admin Only).
func (h *ProductHandler) UpdateProduct(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		response.HandleError(w, r, apperror.WithMessage(apperror.ErrBadRequest, "Product ID is required"))
		return
	}

	var req usecase.UpdateProductRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.HandleError(w, r, apperror.WithMessage(apperror.ErrBadRequest, "Invalid input format"))
		return
	}

	// MED-06: Add input validation
	if errs := validator.Validate(req); errs != nil {
		response.ValidationError(w, r, errs)
		return
	}

	if err := h.uc.UpdateProduct(r.Context(), id, &req); err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.OK(w, r, "Product updated successfully", nil)
}

// ToggleProductStatus mengaktifkan atau menonaktifkan produk (Admin Only).
func (h *ProductHandler) ToggleProductStatus(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		response.HandleError(w, r, apperror.WithMessage(apperror.ErrBadRequest, "Product ID is required"))
		return
	}

	if err := h.uc.ToggleProductStatus(r.Context(), id); err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.OK(w, r, "Product status toggled successfully", nil)
}

// DeleteCategory menghapus kategori jika tidak memiliki produk terkait (Admin Only).
func (h *ProductHandler) DeleteCategory(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		response.HandleError(w, r, apperror.WithMessage(apperror.ErrBadRequest, "Category ID is required"))
		return
	}

	if err := h.uc.DeleteCategory(r.Context(), id); err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.OK(w, r, "Category deleted successfully", nil)
}

// AdjustStock adjusts the product stock (Staff/Admin Only).
func (h *ProductHandler) AdjustStock(w http.ResponseWriter, r *http.Request) {
	var req usecase.AdjustStockRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.HandleError(w, r, apperror.WithMessage(apperror.ErrBadRequest, "Format input tidak valid"))
		return
	}

	if errs := validator.Validate(req); errs != nil {
		response.ValidationError(w, r, errs)
		return
	}

	if err := h.uc.AdjustStock(r.Context(), &req); err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.OK(w, r, "Stock adjusted successfully", nil)
}
