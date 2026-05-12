package db

import (
	"database/sql"
	"errors"
	"fmt"
)

// ErrNotFound adalah error standar jika data tidak ada di DB
// Ini memudahkan kita untuk cek 'if errors.Is(err, db.ErrNotFound)' di Service
var ErrNotFound = errors.New("data tidak ditemukan")

// ScanRow membantu mapping satu baris data
func ScanRow(row *sql.Row, dest ...interface{}) error {
	if err := row.Scan(dest...); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		}
		// Jika error lain (misal koneksi mati), return error aslinya
		return err
	}
	return nil
}

// ScanRows membantu mapping banyak baris data (slice/list)
func ScanRows(rows *sql.Rows, scanFn func() error) error {
	defer rows.Close()

	for rows.Next() {
		if err := scanFn(); err != nil {
			return err
		}
	}

	// Cek apakah ada error saat iterasi rows
	if err := rows.Err(); err != nil {
		return fmt.Errorf("error during rows iteration: %w", err)
	}

	return nil
}
