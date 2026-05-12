package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"zaza/internal/domain/entity"
	"zaza/internal/domain/repository"
)

type voucherRepository struct {
	db *sql.DB
}

// NewVoucherRepository membuat instance baru voucherRepository dengan PostgreSQL.
func NewVoucherRepository(database *sql.DB) repository.VoucherRepository {
	return &voucherRepository{db: database}
}

func (r *voucherRepository) GetByCode(ctx context.Context, code string) (*entity.Voucher, error) {
	var v entity.Voucher
	query := `
		SELECT id, code, discount_type, discount_value, min_order_value, max_discount_cap,
		       valid_from, valid_until, usage_limit, usage_per_user, is_active, created_at
		FROM vouchers WHERE code = $1 AND is_active = TRUE
	`
	var maxCap sql.NullFloat64
	err := r.db.QueryRowContext(ctx, query, code).Scan(
		&v.ID, &v.Code, &v.DiscountType, &v.DiscountValue, &v.MinOrderValue, &maxCap,
		&v.ValidFrom, &v.ValidUntil, &v.UsageLimit, &v.UsagePerUser, &v.IsActive, &v.CreatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("voucherRepository.GetByCode: %w", err)
	}
	if maxCap.Valid {
		v.MaxDiscountCap = &maxCap.Float64
	}
	return &v, nil
}

func (r *voucherRepository) GetByID(ctx context.Context, id int64) (*entity.Voucher, error) {
	var v entity.Voucher
	query := `
		SELECT id, code, discount_type, discount_value, min_order_value, max_discount_cap,
		       valid_from, valid_until, usage_limit, usage_per_user, is_active, created_at
		FROM vouchers WHERE id = $1
	`
	var maxCap sql.NullFloat64
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&v.ID, &v.Code, &v.DiscountType, &v.DiscountValue, &v.MinOrderValue, &maxCap,
		&v.ValidFrom, &v.ValidUntil, &v.UsageLimit, &v.UsagePerUser, &v.IsActive, &v.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("voucherRepository.GetByID: %w", err)
	}
	if maxCap.Valid {
		v.MaxDiscountCap = &maxCap.Float64
	}
	return &v, nil
}

func (r *voucherRepository) CountUsage(ctx context.Context, voucherID int64) (int, error) {
	var count int
	query := `
		SELECT COUNT(vu.id) FROM voucher_usages vu
		LEFT JOIN orders o ON vu.order_id = o.id
		WHERE vu.voucher_id = $1
		  AND (o.id IS NULL OR (o.status != 'CANCELED' AND o.status != 'EXPIRED'))
	`
	err := r.db.QueryRowContext(ctx, query, voucherID).Scan(&count)
	return count, err
}

func (r *voucherRepository) CountUserUsage(ctx context.Context, voucherID, userID int64) (int, error) {
	var count int
	query := `
		SELECT COUNT(vu.id) FROM voucher_usages vu
		LEFT JOIN orders o ON vu.order_id = o.id
		WHERE vu.voucher_id = $1 AND vu.user_id = $2
		  AND (o.id IS NULL OR (o.status != 'CANCELED' AND o.status != 'EXPIRED'))
	`
	err := r.db.QueryRowContext(ctx, query, voucherID, userID).Scan(&count)
	return count, err
}

func (r *voucherRepository) RecordUsage(ctx context.Context, usage *entity.VoucherUsage) error {
	query := `INSERT INTO voucher_usages (voucher_id, user_id, order_id, used_at) VALUES ($1, $2, $3, $4)`
	_, err := r.db.ExecContext(ctx, query, usage.VoucherID, usage.UserID, usage.OrderID, time.Now())
	if err != nil {
		return fmt.Errorf("voucherRepository.RecordUsage: %w", err)
	}
	return nil
}

func (r *voucherRepository) Create(ctx context.Context, v *entity.Voucher) error {
	query := `
		INSERT INTO vouchers (code, discount_type, discount_value, min_order_value, max_discount_cap,
		                      valid_from, valid_until, usage_limit, usage_per_user, is_active)
		VALUES ($1, $2::discount_type, $3, $4, $5, $6, $7, $8, $9, TRUE)
		RETURNING id, created_at
	`
	return r.db.QueryRowContext(ctx, query,
		v.Code, v.DiscountType, v.DiscountValue, v.MinOrderValue, v.MaxDiscountCap,
		v.ValidFrom, v.ValidUntil, v.UsageLimit, v.UsagePerUser,
	).Scan(&v.ID, &v.CreatedAt)
}

func (r *voucherRepository) Update(ctx context.Context, v *entity.Voucher) error {
	query := `
		UPDATE vouchers SET discount_type = $2::discount_type, discount_value = $3,
		  min_order_value = $4, max_discount_cap = $5, valid_from = $6, valid_until = $7,
		  usage_limit = $8, usage_per_user = $9
		WHERE id = $1
	`
	_, err := r.db.ExecContext(ctx, query,
		v.ID, v.DiscountType, v.DiscountValue, v.MinOrderValue, v.MaxDiscountCap,
		v.ValidFrom, v.ValidUntil, v.UsageLimit, v.UsagePerUser,
	)
	return err
}

func (r *voucherRepository) Deactivate(ctx context.Context, id int64) error {
	_, err := r.db.ExecContext(ctx, `UPDATE vouchers SET is_active = FALSE WHERE id = $1`, id)
	return err
}

func (r *voucherRepository) List(ctx context.Context, page, limit int) ([]entity.Voucher, int64, error) {
	offset := (page - 1) * limit
	query := `
		SELECT v.id, v.code, v.discount_type, v.discount_value, v.min_order_value, v.max_discount_cap,
		       v.valid_from, v.valid_until, v.usage_limit, v.usage_per_user, v.is_active, v.created_at,
		       COUNT(vu.id) AS total_used,
		       COUNT(*) OVER() AS total_count
		FROM vouchers v
		LEFT JOIN voucher_usages vu ON vu.voucher_id = v.id
		GROUP BY v.id 
		ORDER BY v.created_at DESC
		LIMIT $1 OFFSET $2
	`
	rows, err := r.db.QueryContext(ctx, query, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("voucherRepository.List: %w", err)
	}
	defer rows.Close()

	var vouchers []entity.Voucher
	var totalCount int64
	for rows.Next() {
		var v entity.Voucher
		var maxCap sql.NullFloat64
		if err := rows.Scan(
			&v.ID, &v.Code, &v.DiscountType, &v.DiscountValue, &v.MinOrderValue, &maxCap,
			&v.ValidFrom, &v.ValidUntil, &v.UsageLimit, &v.UsagePerUser, &v.IsActive, &v.CreatedAt, 
			&v.TotalUsed, &totalCount,
		); err != nil {
			return nil, 0, err
		}
		if maxCap.Valid {
			v.MaxDiscountCap = &maxCap.Float64
		}
		vouchers = append(vouchers, v)
	}
	return vouchers, totalCount, rows.Err()
}
