package repository

import (
	"context"
	"zaza/internal/domain/entity"
)

// VoucherRepository menyediakan kontrak akses data untuk voucher.
type VoucherRepository interface {
	GetByCode(ctx context.Context, code string) (*entity.Voucher, error)
	GetByID(ctx context.Context, id int64) (*entity.Voucher, error)
	CountUsage(ctx context.Context, voucherID int64) (int, error)
	CountUserUsage(ctx context.Context, voucherID, userID int64) (int, error)
	RecordUsage(ctx context.Context, usage *entity.VoucherUsage) error
	Create(ctx context.Context, v *entity.Voucher) error
	Update(ctx context.Context, v *entity.Voucher) error
	Deactivate(ctx context.Context, id int64) error
	List(ctx context.Context, page, limit int) ([]entity.Voucher, int64, error)
}
