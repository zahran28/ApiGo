package entity

import (
	"time"

	"github.com/google/uuid"
)

// NotificationStatus mendefinisikan jenis status untuk notifikasi pesanan.
type NotificationStatus string

const (
	StatusPacking  NotificationStatus = "packing"
	StatusDelivery NotificationStatus = "delivery"
	StatusDone     NotificationStatus = "done"
	StatusRefund   NotificationStatus = "refund"
)

// OrderNotification merepresentasikan entitas notifikasi khusus pesanan dengan UUID PK.
// Ini sesuai dengan ZAZA FEATURE request untuk real-time tracking updates.
type OrderNotification struct {
	ID        uuid.UUID          `json:"id" gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	UserID    int64              `json:"user_id" gorm:"index"`
	OrderID   int64              `json:"order_id" gorm:"index"`
	Type      NotificationStatus `json:"type"`
	Title     string             `json:"title"`
	Message   string             `json:"message"`
	IsRead    bool               `json:"is_read" gorm:"default:false"`
	CreatedAt time.Time          `json:"created_at"`
}

// Map status pesanan ke judul dan pesan notifikasi standar.
var StatusMessages = map[NotificationStatus]struct {
	Title   string
	Message string
}{
	StatusPacking: {
		Title:   "Pesanan Dikemas",
		Message: "Pesananmu sedang dikemas!",
	},
	StatusDelivery: {
		Title:   "Dalam Perjalanan",
		Message: "Pesananmu dikirim! Resi: %s",
	},
	StatusDone: {
		Title:   "Pesanan Tiba",
		Message: "Pesananmu sudah sampai! Beri ulasan yuk.",
	},
	StatusRefund: {
		Title:   "Refund Diproses",
		Message: "Permintaan pengembalian dana sedang diproses.",
	},
}
