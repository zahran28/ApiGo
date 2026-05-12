package usecase_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/google/uuid"
	"zaza/internal/domain/entity"
	"zaza/internal/domain/repository"
	"zaza/internal/domain/usecase"
	"zaza/internal/module/cart"
	"zaza/internal/module/product"
	"zaza/internal/pkg/apperror"
	usecaseImpl "zaza/internal/usecase"
)

// --- Custom Mocks ---

type MockOrderRepo struct {
	CreateFunc       func(ctx context.Context, order *entity.Order) error
	FindByUserIDFunc func(ctx context.Context, userID int64) ([]entity.Order, error)
	FindByIDFunc     func(ctx context.Context, id int64) (*entity.Order, error)
	UpdateStatusFunc func(ctx context.Context, id int64, param repository.UpdateOrderStatusParam) error
	WithTxFunc       func(ctx context.Context, fn func(repository.OrderRepository) error) error
}

func (m *MockOrderRepo) Create(ctx context.Context, order *entity.Order) error { return m.CreateFunc(ctx, order) }
func (m *MockOrderRepo) FindByUserID(ctx context.Context, userID int64) ([]entity.Order, error) { return m.FindByUserIDFunc(ctx, userID) }
func (m *MockOrderRepo) FindByID(ctx context.Context, id int64) (*entity.Order, error) { return m.FindByIDFunc(ctx, id) }
func (m *MockOrderRepo) UpdateStatus(ctx context.Context, id int64, param repository.UpdateOrderStatusParam) error { return m.UpdateStatusFunc(ctx, id, param) }
func (m *MockOrderRepo) WithTx(ctx context.Context, fn func(repository.OrderRepository) error) error { return m.WithTxFunc(ctx, fn) }

type MockAddressRepo struct {
	FindByIDFunc func(ctx context.Context, id int64) (*entity.Address, error)
	// other methods omitted for brevity
}
func (m *MockAddressRepo) FindByID(ctx context.Context, id int64) (*entity.Address, error) { return m.FindByIDFunc(ctx, id) }
func (m *MockAddressRepo) Create(ctx context.Context, address *entity.Address) error { return nil }
func (m *MockAddressRepo) FindByUserID(ctx context.Context, userID int64) ([]entity.Address, error) { return nil, nil }
func (m *MockAddressRepo) Update(ctx context.Context, address *entity.Address) error { return nil }
func (m *MockAddressRepo) Delete(ctx context.Context, id int64) error { return nil }
func (m *MockAddressRepo) SetPrimary(ctx context.Context, userID, addressID int64) error { return nil }


type MockCartRepo struct {
	GetItemsFunc func(ctx context.Context, userID string) ([]cart.CartItem, error)
	ClearFunc    func(ctx context.Context, userID string) error
	// others omitted
}
func (m *MockCartRepo) GetItems(ctx context.Context, userID string) ([]cart.CartItem, error) { return m.GetItemsFunc(ctx, userID) }
func (m *MockCartRepo) Clear(ctx context.Context, userID string) error { return m.ClearFunc(ctx, userID) }
func (m *MockCartRepo) SetItem(ctx context.Context, userID string, item cart.CartItem) error { return nil }
func (m *MockCartRepo) RemoveItem(ctx context.Context, userID, productID string) error { return nil }


type MockProductRepo struct {
	GetByIDFunc       func(ctx context.Context, id string) (*product.Product, error)
	UpdateProductFunc func(ctx context.Context, p *product.Product) error
	// others omitted
}
func (m *MockProductRepo) GetByID(ctx context.Context, id string) (*product.Product, error) { return m.GetByIDFunc(ctx, id) }
func (m *MockProductRepo) UpdateProduct(ctx context.Context, p *product.Product) error { return m.UpdateProductFunc(ctx, p) }
func (m *MockProductRepo) CreateCategory(ctx context.Context, cat *product.Category) error { return nil }
func (m *MockProductRepo) GetCategories(ctx context.Context) ([]product.Category, error) { return nil, nil }
func (m *MockProductRepo) CreateProduct(ctx context.Context, p *product.Product) error { return nil }
func (m *MockProductRepo) GetProductBySlug(ctx context.Context, slug string) (*product.Product, error) { return nil, nil }
func (m *MockProductRepo) SearchProducts(ctx context.Context, params product.SearchParams) ([]product.Product, error) { return nil, nil }

type MockPaymentUC struct {
	CreateChargeFunc  func(ctx context.Context, order *entity.Order) error
	HandleWebhookFunc func(ctx context.Context, payload map[string]interface{}) error
}
func (m *MockPaymentUC) CreateCharge(ctx context.Context, order *entity.Order) error { return m.CreateChargeFunc(ctx, order) }
func (m *MockPaymentUC) HandleWebhook(ctx context.Context, payload map[string]interface{}) error { return m.HandleWebhookFunc(ctx, payload) }


// --- Tests ---

func TestCreateOrderFromCart_Success(t *testing.T) {
	ctx := context.Background()
	userID := int64(1)

	mockAddress := &entity.Address{ID: 1, UserID: userID}
	mockCartItems := []cart.CartItem{{ProductID: "00000000-0000-0000-0000-000000000100", Quantity: 2}}
	mockProduct := &product.Product{ID: uuid.MustParse("00000000-0000-0000-0000-000000000100"), Name: "Test Product", Price: 50000, Stock: 10}

	orderRepo := &MockOrderRepo{
		WithTxFunc: func(ctx context.Context, fn func(repository.OrderRepository) error) error {
			// Stub the tx runner to simply run the fn with the same mock
			return fn(&MockOrderRepo{
				CreateFunc: func(ctx context.Context, order *entity.Order) error { return nil },
			})
		},
	}

	addressRepo := &MockAddressRepo{
		FindByIDFunc: func(ctx context.Context, id int64) (*entity.Address, error) {
			return mockAddress, nil
		},
	}

	cartRepo := &MockCartRepo{
		GetItemsFunc: func(ctx context.Context, uID string) ([]cart.CartItem, error) {
			return mockCartItems, nil
		},
		ClearFunc: func(ctx context.Context, uID string) error {
			return nil
		},
	}

	productRepo := &MockProductRepo{
		GetByIDFunc: func(ctx context.Context, id string) (*product.Product, error) {
			return mockProduct, nil
		},
		UpdateProductFunc: func(ctx context.Context, p *product.Product) error {
			return nil
		},
	}

	paymentUC := &MockPaymentUC{
		CreateChargeFunc: func(ctx context.Context, order *entity.Order) error {
			return nil
		},
	}

	uc := usecaseImpl.NewOrderUsecase(orderRepo, addressRepo, cartRepo, productRepo, paymentUC)

	req := &usecase.CreateOrderRequest{
		AddressID:       1,
		ShippingService: "JNE",
		PaymentMethod:   "bank_transfer",
	}

	order, err := uc.CreateOrderFromCart(ctx, userID, req)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if order == nil {
		t.Fatal("expected order to be created, got nil")
	}

	if order.GrandTotal != 110000 { // (50000 * 2) + 10000 shipping
		t.Errorf("expected grand total 110000, got %f", order.GrandTotal)
	}
}

func TestCreateOrderFromCart_EmptyCart(t *testing.T) {
	ctx := context.Background()
	userID := int64(1)

	mockAddress := &entity.Address{ID: 1, UserID: userID}

	orderRepo := &MockOrderRepo{}
	addressRepo := &MockAddressRepo{
		FindByIDFunc: func(ctx context.Context, id int64) (*entity.Address, error) {
			return mockAddress, nil
		},
	}
	cartRepo := &MockCartRepo{
		GetItemsFunc: func(ctx context.Context, uID string) ([]cart.CartItem, error) {
			return []cart.CartItem{}, nil // Empty cart
		},
	}
	productRepo := &MockProductRepo{}
	paymentUC := &MockPaymentUC{}

	uc := usecaseImpl.NewOrderUsecase(orderRepo, addressRepo, cartRepo, productRepo, paymentUC)

	req := &usecase.CreateOrderRequest{AddressID: 1}

	_, err := uc.CreateOrderFromCart(ctx, userID, req)

	if err == nil {
		t.Fatal("expected error due to empty cart, got nil")
	}

	appErr, ok := err.(*apperror.AppError)
	if !ok || appErr.HTTPCode != http.StatusBadRequest {
		t.Errorf("expected 400 Bad Request error, got %v", err)
	}
}
