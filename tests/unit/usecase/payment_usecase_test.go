package usecase_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/midtrans/midtrans-go/coreapi"
	"zaza/internal/domain/entity"
	"zaza/internal/domain/repository"
	"zaza/internal/module/product"
	"zaza/internal/pkg/mailer"
	"zaza/internal/pkg/midtrans"
	usecaseImpl "zaza/internal/usecase"
)

// --- Mocks ---

type MockOrderRepo struct {
	repository.OrderRepository
	UpdateStatusFunc   func(ctx context.Context, id int64, param repository.UpdateOrderStatusParam) error
	FindByIDFunc       func(ctx context.Context, id int64) (*entity.Order, error)
	CreateHistoryFunc  func(ctx context.Context, history *entity.OrderStatusHistory) error
}

func (m *MockOrderRepo) UpdateStatus(ctx context.Context, id int64, param repository.UpdateOrderStatusParam) error {
	if m.UpdateStatusFunc != nil {
		return m.UpdateStatusFunc(ctx, id, param)
	}
	return nil
}

func (m *MockOrderRepo) FindByID(ctx context.Context, id int64) (*entity.Order, error) {
	if m.FindByIDFunc != nil {
		return m.FindByIDFunc(ctx, id)
	}
	return &entity.Order{
		ID:            id,
		Status:        entity.OrderStatusPending,
		Items:         []entity.OrderItem{{ProductID: "prod-1", Qty: 2, Variant: "L"}},
		Address:       entity.OrderAddress{Email: "test@test.com"},
		OrderNumber:   "ZAZA-123",
		GrandTotal:    50000,
		PaymentMethod: "bank_transfer",
	}, nil
}

func (m *MockOrderRepo) CreateHistory(ctx context.Context, history *entity.OrderStatusHistory) error {
	if m.CreateHistoryFunc != nil {
		return m.CreateHistoryFunc(ctx, history)
	}
	return nil
}

func (m *MockOrderRepo) WithTx(ctx context.Context, fn func(repository.OrderRepository) error) error {
	// Directly execute the function with the mock repo to simulate transaction commit
	return fn(m)
}

type MockProductRepo struct {
	product.Repository
	GetByIDForUpdateFunc func(ctx context.Context, id string) (*entity.Product, error)
	UpdateStockFunc      func(ctx context.Context, id string, stock int, attrs string) error
	UpdateFunc           func(ctx context.Context, p *entity.Product) error
}

func (m *MockProductRepo) GetByIDForUpdate(ctx context.Context, id string) (*entity.Product, error) {
	if m.GetByIDForUpdateFunc != nil {
		return m.GetByIDForUpdateFunc(ctx, id)
	}
	return &entity.Product{
		ID:         id,
		Stock:      10,
		Attributes: `{"L": 5}`,
		IsActive:   true,
	}, nil
}

func (m *MockProductRepo) UpdateStock(ctx context.Context, id string, stock int, attrs string) error {
	if m.UpdateStockFunc != nil {
		return m.UpdateStockFunc(ctx, id, stock, attrs)
	}
	return nil
}

func (m *MockProductRepo) Update(ctx context.Context, p *entity.Product) error {
	if m.UpdateFunc != nil {
		return m.UpdateFunc(ctx, p)
	}
	return nil
}

type MockPaymentGateway struct {
	CreateChargeFunc    func(ctx context.Context, req *midtrans.ChargeRequest) (*coreapi.ChargeResponse, error)
	VerifySignatureFunc func(orderIDStr, statusCode, grossAmountStr, signatureKey string) error
}

func (m *MockPaymentGateway) CreateCharge(ctx context.Context, req *midtrans.ChargeRequest) (*coreapi.ChargeResponse, error) {
	return m.CreateChargeFunc(ctx, req)
}

func (m *MockPaymentGateway) VerifySignature(orderIDStr, statusCode, grossAmountStr, signatureKey string) error {
	return m.VerifySignatureFunc(orderIDStr, statusCode, grossAmountStr, signatureKey)
}

// --- Tests ---

func TestPaymentUsecase_HandleWebhook_Success(t *testing.T) {
	statusUpdated := false
	stockUpdated := false
	historyCreated := false

	mockOrderRepo := &MockOrderRepo{
		UpdateStatusFunc: func(ctx context.Context, id int64, param repository.UpdateOrderStatusParam) error {
			if id == 123 && param.Status == entity.OrderStatusOrder {
				statusUpdated = true
			}
			return nil
		},
		CreateHistoryFunc: func(ctx context.Context, history *entity.OrderStatusHistory) error {
			if history.OrderID == 123 && history.Status == entity.OrderStatusOrder {
				historyCreated = true
			}
			return nil
		},
	}

	mockProductRepo := &MockProductRepo{
		GetByIDForUpdateFunc: func(ctx context.Context, id string) (*entity.Product, error) {
			return &entity.Product{
				ID:         id,
				Stock:      10,
				Attributes: `{"L": 5}`,
				IsActive:   true,
			}, nil
		},
		UpdateStockFunc: func(ctx context.Context, id string, stock int, attrs string) error {
			if id == "prod-1" && stock == 8 && attrs == `{"L":3}` {
				stockUpdated = true
			}
			return nil
		},
	}

	mockGateway := &MockPaymentGateway{
		VerifySignatureFunc: func(o, s, g, sig string) error {
			return nil // valid signature
		},
	}

	// We can pass a nil mailer for testing if we don't care about emails
	uc := usecaseImpl.NewPaymentUsecase(mockOrderRepo, mockProductRepo, nil, mockGateway, "http://frontend")

	payload := map[string]interface{}{
		"order_id":           "123",
		"status_code":        "200",
		"gross_amount":       "50000",
		"signature_key":      "valid_signature",
		"transaction_status": "settlement",
	}

	err := uc.HandleWebhook(context.Background(), payload)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if !statusUpdated {
		t.Errorf("expected order status to be updated to ORDER")
	}
	if !stockUpdated {
		t.Errorf("expected stock to be atomically deducted")
	}
	if !historyCreated {
		t.Errorf("expected order history to be inserted")
	}
}

func TestPaymentUsecase_HandleWebhook_InvalidSignature(t *testing.T) {
	mockGateway := &MockPaymentGateway{
		VerifySignatureFunc: func(o, s, g, sig string) error {
			return errors.New("invalid signature")
		},
	}

	uc := usecaseImpl.NewPaymentUsecase(&MockOrderRepo{}, &MockProductRepo{}, nil, mockGateway, "")

	payload := map[string]interface{}{
		"order_id":           "123",
		"status_code":        "200",
		"gross_amount":       "50000",
		"signature_key":      "invalid_signature",
		"transaction_status": "settlement",
	}

	err := uc.HandleWebhook(context.Background(), payload)
	if err == nil {
		t.Fatal("expected error for invalid signature, got nil")
	}
}
