package usecase

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"zaza/internal/domain/entity"
	"zaza/internal/domain/repository"
	"zaza/internal/domain/usecase"
	"zaza/internal/pkg/apperror"
)

type cartUsecase struct {
	repo        repository.CartRepository
	productRepo repository.ProductRepository
}

// NewCartUsecase membuat instance baru cartUsecase.
func NewCartUsecase(repo repository.CartRepository, productRepo repository.ProductRepository) usecase.CartUsecase {
	return &cartUsecase{
		repo:        repo,
		productRepo: productRepo,
	}
}

func (u *cartUsecase) AddToCart(ctx context.Context, userID string, req *usecase.AddToCartRequest) error {
	if req.Quantity <= 0 {
		return apperror.WithMessage(apperror.ErrBadRequest, "jumlah barang tidak valid")
	}

	p, err := u.productRepo.GetByID(ctx, req.ProductID)
	if err != nil {
		return apperror.WithMessage(apperror.ErrNotFound, "produk tidak ditemukan")
	}

	// Validasi stok (dengan size jika ada)
	if req.Size != "" {
		sizeStock, found := u.getSizeStock(p.Attributes, req.Size)
		if !found {
			return apperror.WithMessage(apperror.ErrBadRequest, fmt.Sprintf("ukuran %s tidak tersedia", req.Size))
		}
		if sizeStock < req.Quantity {
			return apperror.WithMessage(apperror.ErrInsufficientStock, "stok ukuran ini tidak mencukupi")
		}
	} else if p.Stock < req.Quantity {
		return apperror.WithMessage(apperror.ErrInsufficientStock, "stok tidak mencukupi")
	}

	itemKey := req.ProductID
	if req.Size != "" {
		itemKey = fmt.Sprintf("%s:%s", req.ProductID, strings.ToUpper(req.Size))
	}

	exists, _ := u.repo.HasItem(ctx, userID, itemKey)
	if exists {
		return apperror.WithMessage(apperror.ErrConflict, "barang sudah ada di keranjang")
	}

	item := entity.CartItem{
		ProductID: itemKey,
		Name:      p.Name,
		Size:      strings.ToUpper(req.Size),
		Price:     p.Price,
		Quantity:  req.Quantity,
		Weight:    float64(p.Weight),
		UpdatedAt: time.Now(),
	}

	if err := u.repo.SetItem(ctx, userID, item); err != nil {
		return apperror.WithMessage(apperror.ErrInternalServer, "gagal menyimpan ke keranjang")
	}
	return nil
}

func (u *cartUsecase) GetCart(ctx context.Context, userID string) (*usecase.CartResponse, error) {
	items, err := u.repo.GetItems(ctx, userID)
	if err != nil {
		return nil, apperror.WithMessage(apperror.ErrInternalServer, "gagal mengambil data keranjang")
	}

	// HIGH-07: Batch fetch all products in a single query instead of N+1 individual fetches.
	cleanIDs := make([]string, 0, len(items))
	for _, it := range items {
		cleanIDs = append(cleanIDs, strings.Split(it.ProductID, ":")[0])
	}

	productMap := make(map[string]*entity.Product)
	if len(cleanIDs) > 0 {
		products, fetchErr := u.productRepo.GetByIDs(ctx, cleanIDs)
		if fetchErr == nil {
			for i := range products {
				productMap[products[i].ID.String()] = &products[i]
			}
		}
	}

	var validItems []entity.CartItem
	var total float64
	var totalItems int
	for _, it := range items {
		baseID := strings.Split(it.ProductID, ":")[0]
		size := ""
		if parts := strings.Split(it.ProductID, ":"); len(parts) > 1 {
			size = parts[1]
		}

		prod, ok := productMap[baseID]
		if !ok || prod == nil {
			// Product was deleted or is no longer valid, prune it
			_ = u.repo.RemoveItem(ctx, userID, it.ProductID)
			continue
		}

		stock := prod.Stock
		if size != "" {
			if sizeStock, found := u.getSizeStock(prod.Attributes, size); found {
				stock = sizeStock
			}
		}

		it.Stock = stock
		total += it.Price * float64(it.Quantity)
		totalItems += it.Quantity
		validItems = append(validItems, it)
	}

	return &usecase.CartResponse{
		Items:      validItems,
		TotalPrice:  total,
		TotalItems: totalItems,
	}, nil
}

func (u *cartUsecase) UpdateQuantity(ctx context.Context, userID string, productID string, qty int) error {
	locked, _ := u.repo.IsLocked(ctx, userID)
	if locked {
		return apperror.WithMessage(apperror.ErrForbidden, "keranjang dikunci selama proses pembayaran")
	}

	if qty <= 0 {
		return u.repo.RemoveItem(ctx, userID, productID)
	}

	items, err := u.repo.GetItems(ctx, userID)
	if err != nil {
		return apperror.WithMessage(apperror.ErrInternalServer, "gagal mengambil data keranjang")
	}

	for _, item := range items {
		if item.ProductID == productID {
			stock, err := u.getActualStock(ctx, productID)
			if err != nil {
				return apperror.WithMessage(apperror.ErrNotFound, "stok produk tidak ditemukan")
			}

			if qty > stock {
				return apperror.WithMessage(apperror.ErrInsufficientStock, "stok tidak mencukupi")
			}

			item.Quantity = qty
			item.UpdatedAt = time.Now()
			return u.repo.SetItem(ctx, userID, item)
		}
	}
	return apperror.WithMessage(apperror.ErrNotFound, "barang tidak ada di keranjang")
}

func (u *cartUsecase) RemoveItem(ctx context.Context, userID string, productID string) error {
	locked, _ := u.repo.IsLocked(ctx, userID)
	if locked {
		return apperror.WithMessage(apperror.ErrForbidden, "keranjang dikunci selama proses pembayaran")
	}

	return u.repo.RemoveItem(ctx, userID, productID)
}

func (u *cartUsecase) ClearCart(ctx context.Context, userID string) error {
	return u.repo.Clear(ctx, userID)
}

func (u *cartUsecase) MergeCart(ctx context.Context, guestID string, userID string) error {
	guestItems, err := u.repo.GetItems(ctx, guestID)
	if err != nil || len(guestItems) == 0 {
		return nil
	}

	userItems, _ := u.repo.GetItems(ctx, userID)
	userItemMap := make(map[string]entity.CartItem)
	for _, it := range userItems {
		userItemMap[it.ProductID] = it
	}

	for _, gIt := range guestItems {
		if uIt, exists := userItemMap[gIt.ProductID]; exists {
			uIt.Quantity += gIt.Quantity
			uIt.UpdatedAt = time.Now()
			_ = u.repo.SetItem(ctx, userID, uIt)
		} else {
			gIt.UpdatedAt = time.Now()
			_ = u.repo.SetItem(ctx, userID, gIt)
		}
	}

	return u.repo.Clear(ctx, guestID)
}

// ==========================================
// HELPERS (INTERNAL)
// ==========================================

func (u *cartUsecase) getSizeStock(attributes json.RawMessage, size string) (int, bool) {
	if len(attributes) == 0 {
		return 0, false
	}

	var attrs struct {
		Sizes []struct {
			Name  string `json:"name"`
			Stock int    `json:"stock"`
		} `json:"sizes"`
	}
	if err := json.Unmarshal(attributes, &attrs); err != nil {
		return 0, false
	}

	for _, s := range attrs.Sizes {
		if strings.EqualFold(s.Name, size) {
			return s.Stock, true
		}
	}
	return 0, false
}

func (u *cartUsecase) getActualStock(ctx context.Context, cartProductID string) (int, error) {
	parts := strings.Split(cartProductID, ":")
	baseID := parts[0]
	size := ""
	if len(parts) > 1 {
		size = parts[1]
	}

	p, err := u.productRepo.GetByID(ctx, baseID)
	if err != nil {
		return 0, err
	}

	if size != "" {
		stock, found := u.getSizeStock(p.Attributes, size)
		if !found {
			return 0, fmt.Errorf("size %s not found", size)
		}
		return stock, nil
	}
	return p.Stock, nil
}
