package usecase

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"zaza/internal/domain/entity"
	"zaza/internal/domain/repository"
	"zaza/internal/domain/usecase"
	"zaza/internal/pkg/apperror"
	"zaza/internal/pkg/cache"
	"zaza/internal/pkg/worker"

	"github.com/google/uuid"
	"github.com/gosimple/slug"
	"github.com/redis/go-redis/v9"
)

type productUsecase struct {
	repo       repository.ProductRepository
	searchRepo repository.SearchRepository
	rdb        *redis.Client
}

// NewProductUsecase membuat instance baru productUsecase.
func NewProductUsecase(repo repository.ProductRepository, searchRepo repository.SearchRepository, rdb *redis.Client) usecase.ProductUsecase {
	return &productUsecase{repo: repo, searchRepo: searchRepo, rdb: rdb}
}

// ==========================================
// 1. LOGIC KATEGORI
// ==========================================

func (u *productUsecase) CreateCategory(ctx context.Context, req *usecase.CreateCategoryRequest) error {
	if strings.TrimSpace(req.Name) == "" {
		return apperror.WithMessage(apperror.ErrBadRequest, "category name cannot be empty")
	}

	name := strings.ToLower(strings.TrimSpace(req.Name))
	cat := &entity.Category{
		ID:              uuid.New(),
		Name:            name,
		Slug:            slug.Make(name),
		Description:     req.Description,
		MetaTitle:       req.MetaTitle,
		MetaDescription: req.MetaDescription,
		IsFeatured:      req.IsFeatured,
	}

	// SEO fallback logic
	if cat.MetaTitle == "" {
		cat.MetaTitle = "Jual " + cat.Name + " Original dan Termurah | Zaza E-Commerce"
	}

	if cat.MetaDescription == "" && cat.Description != "" {
		if len(cat.Description) > 155 {
			cat.MetaDescription = cat.Description[:155] + "..."
		} else {
			cat.MetaDescription = cat.Description
		}
	} else if cat.MetaDescription == "" {
		cat.MetaDescription = "Temukan berbagai produk " + cat.Name + " terbaik dengan harga terjangkau hanya di Zaza."
	}

	if err := u.repo.CreateCategory(ctx, cat); err != nil {
		return apperror.WithMessage(apperror.ErrInternalServer, "failed to create category")
	}

	// Invalidate Categories cache (HIGH-03)
	_ = u.rdb.Del(ctx, "categories:all")

	return nil
}

func (u *productUsecase) GetCategories(ctx context.Context) ([]entity.Category, error) {
	cacheKey := "categories:all"
	// Check cache (HIGH-03)
	if cached, err := u.rdb.Get(ctx, cacheKey).Result(); err == nil {
		var cats []entity.Category
		if err := json.Unmarshal([]byte(cached), &cats); err == nil {
			return cats, nil
		}
	}

	categories, err := u.repo.GetCategories(ctx)
	if err != nil {
		return nil, apperror.WithMessage(apperror.ErrInternalServer, "failed to retrieve categories")
	}

	// Save to cache (TTL 15m)
	if data, err := json.Marshal(categories); err == nil {
		_ = u.rdb.Set(ctx, cacheKey, data, 15*time.Minute)
	}

	return categories, nil
}

// ==========================================
// 2. LOGIC PRODUK
// ==========================================

func (u *productUsecase) CreateProduct(ctx context.Context, req *usecase.CreateProductRequest) error {
	if strings.TrimSpace(req.Name) == "" {
		return apperror.WithMessage(apperror.ErrBadRequest, "product name cannot be empty")
	}
	if req.Price <= 0 {
		return apperror.WithMessage(apperror.ErrBadRequest, "product price must be greater than 0")
	}

	sku := req.SKU
	if strings.TrimSpace(sku) == "" {
		sku = fmt.Sprintf("ZZA-PRD-%d", time.Now().UnixMilli()%1000000)
	}

	var catIDPtr *uuid.UUID
	if req.CategoryID != "" && req.CategoryID != "00000000-0000-0000-0000-000000000000" {
		if catID, err := uuid.Parse(req.CategoryID); err == nil {
			// Phase 4.1: Validate category existence
			_, catErr := u.repo.GetCategoryByID(ctx, catID.String())
			if catErr != nil {
				return apperror.WithMessage(apperror.ErrBadRequest, "invalid category_id: category does not exist")
			}
			catIDPtr = &catID
		}
	}
	
	p := &entity.Product{
		ID:              uuid.New(),
		CategoryID:      catIDPtr,
		SKU:             sku,
		Name:            req.Name,
		Slug:            slug.Make(req.Name),
		Description:     func() string {
			if strings.TrimSpace(req.Description) == "" {
				return "No description provided for " + req.Name
			}
			return req.Description
		}(),
		Price:           req.Price,
		OriginalPrice:   req.OriginalPrice,
		Stock:           req.Stock,
		IsActive:        req.IsActive,
		MetaTitle:       req.MetaTitle,
		MetaDescription: req.MetaDescription,
		Badge:           req.Badge,
		Weight:          req.Weight,
	}

	if req.DiscountStartAt != "" {
		t, parseErr := time.Parse("2006-01-02 15:04:05", req.DiscountStartAt)
		// MED-13: Return error instead of silently creating zero-time (permanently active discount).
		if parseErr != nil {
			return apperror.WithMessage(apperror.ErrBadRequest, "invalid discount_start_at format, use: 2006-01-02 15:04:05")
		}
		p.DiscountStartAt = &t
	}
	if req.DiscountEndAt != "" {
		t, parseErr := time.Parse("2006-01-02 15:04:05", req.DiscountEndAt)
		if parseErr != nil {
			return apperror.WithMessage(apperror.ErrBadRequest, "invalid discount_end_at format, use: 2006-01-02 15:04:05")
		}
		p.DiscountEndAt = &t
	}

	if req.Attributes != "" {
		p.Attributes = json.RawMessage(req.Attributes)
	} else {
		p.Attributes = json.RawMessage(`{}`)
	}
	if req.Images != "" {
		p.Images = json.RawMessage(req.Images)
	} else {
		p.Images = json.RawMessage(`[]`)
	}

	if err := u.validateStockAndPrice(p); err != nil {
		return err
	}

	// SEO fallback
	if p.MetaTitle == "" {
		p.MetaTitle = p.Name + " | Zaza E-Commerce"
	}

	if err := u.repo.CreateProduct(ctx, p); err != nil {
		slog.Error("Failed to create product in DB", "error", err, "slug", p.Slug)
		
		// Phase 4.1: Handle duplicate slug/name gracefully
		if strings.Contains(err.Error(), "duplicate key") || strings.Contains(err.Error(), "unique constraint") {
			return apperror.WithMessage(apperror.ErrConflict, fmt.Sprintf("product with name/slug '%s' already exists", p.Name))
		}
		
		return apperror.WithMessage(apperror.ErrInternalServer, "failed to create product")
	}

	// Phase 4.1: Invalidate search results cache instantly
	_ = cache.ClearProductSearchCache(ctx, u.rdb)
	_ = u.rdb.Del(ctx, "admin:stats")

	// 🔍 Sync to Elasticsearch via Queue (Audit #9)
	u.pushSearchSearchTask(ctx, worker.TaskIndexProduct, p)

	return nil
}

func (u *productUsecase) GetProductBySlug(ctx context.Context, slugStr string) (*entity.Product, error) {
	if strings.TrimSpace(slugStr) == "" {
		return nil, apperror.WithMessage(apperror.ErrBadRequest, "slug tidak valid")
	}

	cacheKey := fmt.Sprintf("product:slug:%s", slugStr)
	// Check cache (HIGH-03)
	if cached, err := u.rdb.Get(ctx, cacheKey).Result(); err == nil {
		var p entity.Product
		if err := json.Unmarshal([]byte(cached), &p); err == nil {
			u.applySmartPrice(&p)
			return &p, nil
		}
	}

	p, err := u.repo.GetProductBySlug(ctx, slugStr)
	if err != nil {
		return nil, apperror.WithMessage(apperror.ErrNotFound, "product not found")
	}

	// Save to cache (TTL 5m - products change more often than categories)
	if data, err := json.Marshal(p); err == nil {
		_ = u.rdb.Set(ctx, cacheKey, data, 5*time.Minute)
	}

	u.applySmartPrice(p)
	return p, nil
}

func (u *productUsecase) SearchProducts(ctx context.Context, params usecase.SearchProductParams) ([]entity.Product, int64, error) {
	if params.Page <= 0 {
		params.Page = 1
	}
	if params.Limit <= 0 {
		params.Limit = 20
	}
	offset := (params.Page - 1) * params.Limit

	// Status management
	status := params.Status
	if status == "" {
		status = "all"
	}

	// MED-01: Cache-aside for product search (hot path).
	// Short TTL (60s) balances freshness vs DB load at 500K DAU.
	cacheKey := fmt.Sprintf("products:search:q=%s:c=%s:min=%.0f:max=%.0f:p=%d:l=%d:st=%s",
		params.Query, params.CategoryID, params.MinPrice, params.MaxPrice, params.Page, params.Limit, status)

	type cachedResult struct {
		Products []entity.Product `json:"products"`
		Total    int64            `json:"total"`
	}

	if cached, err := u.rdb.Get(ctx, cacheKey).Result(); err == nil {
		var res cachedResult
		if err := json.Unmarshal([]byte(cached), &res); err == nil {
			for i := range res.Products {
				u.applySmartPrice(&res.Products[i])
			}
			return res.Products, res.Total, nil
		}
	}

	var products []entity.Product
	var total int64
	var err error

	// 🔍 Try searching via Elasticsearch first
	if u.searchRepo != nil {
		ids, esTotal, esErr := u.searchRepo.SearchProducts(ctx, params.Query, params.CategoryID, params.MinPrice, params.MaxPrice, params.Limit, offset)
		if esErr == nil && len(ids) > 0 {
			products, err = u.repo.GetByIDs(ctx, ids)
			total = esTotal
			
			// ⚡ RESILIENCE (HI-15): If ES returns IDs but DB finds none (stale index), fallback to DB
			if len(products) == 0 {
				slog.Warn("Elasticsearch returned stale IDs, falling back to database", "ids", ids)
				products, total, err = u.repo.SearchProducts(ctx, params.Query, params.CategoryID, params.MinPrice, params.MaxPrice, params.Limit, offset, status)
			}
		} else {
			if esErr != nil {
				slog.Warn("Elasticsearch search failed, falling back to database", "error", esErr)
			} else {
				slog.Debug("Elasticsearch returned 0 results, falling back to database")
			}
			products, total, err = u.repo.SearchProducts(ctx, params.Query, params.CategoryID, params.MinPrice, params.MaxPrice, params.Limit, offset, status)
		}
	} else {
		// Fallback to database ILIKE search
		products, total, err = u.repo.SearchProducts(ctx, params.Query, params.CategoryID, params.MinPrice, params.MaxPrice, params.Limit, offset, status)
	}

	if err != nil {
		slog.Error("Failed to search products", "error", err)
		return nil, 0, apperror.WithMessage(apperror.ErrInternalServer, "failed to search products")
	}

	// Cache the raw result before applying smart price
	if data, mErr := json.Marshal(cachedResult{Products: products, Total: total}); mErr == nil {
		_ = u.rdb.Set(ctx, cacheKey, data, 60*time.Second)
	}

	for i := range products {
		u.applySmartPrice(&products[i])
	}

	return products, total, nil
}

func (u *productUsecase) UpdateProduct(ctx context.Context, id string, req *usecase.UpdateProductRequest) error {
	existing, err := u.repo.GetByID(ctx, id)
	if err != nil {
		return apperror.WithMessage(apperror.ErrNotFound, "product not found")
	}

	existing.Name = req.Name
	existing.Price = req.Price
	existing.OriginalPrice = req.OriginalPrice
	existing.Stock = req.Stock
	existing.IsActive = req.IsActive
	existing.Description = req.Description
	existing.Badge = req.Badge
	existing.SKU = req.SKU
	existing.Weight = req.Weight
	existing.MetaTitle = req.MetaTitle
	existing.MetaDescription = req.MetaDescription

	if req.CategoryID != "" && req.CategoryID != "00000000-0000-0000-0000-000000000000" {
		if catID, err := uuid.Parse(req.CategoryID); err == nil {
			existing.CategoryID = &catID
		}
	} else {
		existing.CategoryID = nil
	}

	if req.DiscountStartAt != "" {
		t, parseErr := time.Parse("2006-01-02 15:04:05", req.DiscountStartAt)
		if parseErr != nil {
			return apperror.WithMessage(apperror.ErrBadRequest, "invalid discount_start_at format, use: 2006-01-02 15:04:05")
		}
		existing.DiscountStartAt = &t
	}
	if req.DiscountEndAt != "" {
		t, parseErr := time.Parse("2006-01-02 15:04:05", req.DiscountEndAt)
		if parseErr != nil {
			return apperror.WithMessage(apperror.ErrBadRequest, "invalid discount_end_at format, use: 2006-01-02 15:04:05")
		}
		existing.DiscountEndAt = &t
	}

	if req.Attributes != "" {
		existing.Attributes = json.RawMessage(req.Attributes)
	}
	if req.Images != "" {
		existing.Images = json.RawMessage(req.Images)
	}

	if err := u.validateStockAndPrice(existing); err != nil {
		return err
	}

	existing.Slug = slug.Make(existing.Name)

	if err := u.repo.UpdateProduct(ctx, existing); err != nil {
		return apperror.WithMessage(apperror.ErrInternalServer, "failed to update product")
	}

	// Invalidate Cache (Phase 4.1: Instant admin update)
	_ = cache.ClearProductSearchCache(ctx, u.rdb)
	_ = cache.ClearProductDetailCache(ctx, u.rdb, existing.Slug)
	_ = u.rdb.Del(ctx, "admin:stats")

	// 🔍 Sync to Elasticsearch via Queue (Audit #9)
	u.pushSearchSearchTask(ctx, worker.TaskIndexProduct, existing)

	return nil
}

func (u *productUsecase) ToggleProductStatus(ctx context.Context, id string) error {
	if id == "" {
		return apperror.WithMessage(apperror.ErrBadRequest, "ID produk wajib diisi")
	}

	// Get existing to find slug for invalidation
	existing, _ := u.repo.GetByID(ctx, id)

	if err := u.repo.ToggleProductStatus(ctx, id); err != nil {
		return apperror.WithMessage(apperror.ErrInternalServer, "gagal mengupdate status produk")
	}

	// Invalidate Cache (Phase 4.1: Instant admin update)
	_ = cache.ClearProductSearchCache(ctx, u.rdb)
	if existing != nil {
		_ = cache.ClearProductDetailCache(ctx, u.rdb, existing.Slug)
		
		// 🔍 Sync to Elasticsearch via Queue (Audit #9)
		u.pushSearchSearchTask(ctx, worker.TaskIndexProduct, existing)
	}
	_ = u.rdb.Del(ctx, "admin:stats")

	return nil
}

func (u *productUsecase) UpdateCategory(ctx context.Context, id string, req *usecase.UpdateCategoryRequest) error {
	existing, err := u.repo.GetCategoryByID(ctx, id)
	if err != nil {
		return apperror.WithMessage(apperror.ErrNotFound, "category not found")
	}

	name := strings.ToLower(strings.TrimSpace(req.Name))
	existing.Name = name
	existing.Slug = slug.Make(name)
	existing.Description = req.Description
	existing.MetaTitle = req.MetaTitle
	existing.MetaDescription = req.MetaDescription
	existing.IsFeatured = req.IsFeatured

	// Meta fallback
	if existing.MetaTitle == "" {
		existing.MetaTitle = "Jual " + existing.Name + " Original | Zaza"
	}
	if existing.MetaDescription == "" && existing.Description != "" {
		if len(existing.Description) > 155 {
			existing.MetaDescription = existing.Description[:155] + "..."
		} else {
			existing.MetaDescription = existing.Description
		}
	}

	if err := u.repo.UpdateCategory(ctx, existing); err != nil {
		return apperror.WithMessage(apperror.ErrInternalServer, "failed to update category")
	}

	// Invalidate Categories cache
	_ = u.rdb.Del(ctx, "categories:all")

	return nil
}

const (
	// MaxPrice adalah batas maksimum harga untuk kolom NUMERIC(12, 2) di Postgres.
	MaxPrice = 9999999999.99
)

func (u *productUsecase) validateStockAndPrice(p *entity.Product) error {
	if p.Price < 0 || p.OriginalPrice < 0 {
		return apperror.WithMessage(apperror.ErrBadRequest, "price cannot be negative")
	}
	if p.Price > MaxPrice || p.OriginalPrice > MaxPrice {
		return apperror.WithMessage(apperror.ErrBadRequest, fmt.Sprintf("price cannot exceed maximum limit %.2f", MaxPrice))
	}
	if p.Weight < 0 {
		return apperror.WithMessage(apperror.ErrBadRequest, "weight cannot be negative")
	}
	if p.Stock < 0 {
		return apperror.WithMessage(apperror.ErrBadRequest, "stock cannot be negative")
	}

	if len(p.Attributes) > 0 {
		var attrs struct {
			Sizes []struct {
				Name  string `json:"name"`
				Stock int    `json:"stock"`
			} `json:"sizes"`
		}
		if err := json.Unmarshal(p.Attributes, &attrs); err == nil && len(attrs.Sizes) > 0 {
			totalStock := 0
			for _, s := range attrs.Sizes {
				if s.Stock < 0 {
					return apperror.WithMessage(apperror.ErrBadRequest, fmt.Sprintf("stock for size %s cannot be negative", s.Name))
				}
				totalStock += s.Stock
			}
			p.Stock = totalStock
		}
	}
	return nil
}

func (u *productUsecase) applySmartPrice(p *entity.Product) {
	now := time.Now()
	isDiscountValid := p.OriginalPrice > 0 &&
		p.DiscountStartAt != nil && now.After(*p.DiscountStartAt) &&
		p.DiscountEndAt != nil && now.Before(*p.DiscountEndAt)

	if !isDiscountValid {
		if p.OriginalPrice > 0 {
			p.Price = p.OriginalPrice
		}
	}
}

func (u *productUsecase) DeleteCategory(ctx context.Context, id string) error {
	if id == "" {
		return apperror.WithMessage(apperror.ErrBadRequest, "ID kategori wajib diisi")
	}

	// Logic check: Check if category has products before deleting
	products, _, err := u.repo.SearchProducts(ctx, "", id, 0, 0, 1, 0, "all")
	if err == nil && len(products) > 0 {
		return apperror.New(http.StatusConflict, "CONFLICT", "Category cannot be deleted as it still has active products")
	}

	if err := u.repo.DeleteCategory(ctx, id); err != nil {
		return apperror.WithMessage(apperror.ErrInternalServer, "failed to delete category")
	}

	// Invalidate cache
	_ = u.rdb.Del(ctx, "categories:all")

	return nil
}

func (u *productUsecase) GetSuggestions(ctx context.Context, query string) ([]string, error) {
	if query == "" {
		return []string{}, nil
	}

	if u.searchRepo == nil {
		return []string{}, nil
	}

	return u.searchRepo.GetSuggestions(ctx, query, 10)
}

func (u *productUsecase) AdjustStock(ctx context.Context, req *usecase.AdjustStockRequest) error {
	p, err := u.repo.GetByID(ctx, req.ProductID)
	if err != nil {
		return apperror.WithMessage(apperror.ErrNotFound, "produk tidak ditemukan")
	}

	// 1. Adjust Stock logic
	if err := p.AdjustStock(req.Size, req.Amount); err != nil {
		return apperror.WithMessage(apperror.ErrBadRequest, err.Error())
	}

	// 2. Update Database
	if err := u.repo.UpdateProduct(ctx, p); err != nil {
		return apperror.WithMessage(apperror.ErrInternalServer, "gagal menyimpan perubahan stok")
	}

	// 3. Use updated p directly
	updated := p

	// 3. Invalidate Cache
	_ = cache.ClearProductSearchCache(ctx, u.rdb)
	_ = cache.ClearProductDetailCache(ctx, u.rdb, updated.Slug)
	_ = u.rdb.Del(ctx, "admin:stats")

	// 4. Sync to Elasticsearch via Queue (Audit #9)
	u.pushSearchSearchTask(ctx, worker.TaskIndexProduct, updated)

	slog.Info("Inventory adjusted", "product_id", req.ProductID, "amount", req.Amount, "reason", req.Reason)
	return nil
}

func (u *productUsecase) pushSearchSearchTask(ctx context.Context, taskType worker.SearchTaskType, p *entity.Product) {
	task := worker.SearchTask{
		Type:    taskType,
		Product: p,
	}
	data, _ := json.Marshal(task)
	if err := u.rdb.RPush(ctx, worker.SearchQueueKey, data).Err(); err != nil {
		slog.Error("Failed to push search task to Redis", "error", err, "product_id", p.ID)
		
		// Fallback to goroutine if Redis fails to ensure sync attempt
		go func() {
			if u.searchRepo != nil {
				_ = u.searchRepo.IndexProduct(context.Background(), p)
			}
		}()
	}
}

