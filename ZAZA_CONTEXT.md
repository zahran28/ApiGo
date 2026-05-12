# ZAZA Project — AI Context File
> **Baca file ini pertama kali di setiap sesi baru untuk memahami konteks proyek ZAZA.**
> Last updated: 2026-05-05

---

## 🧠 Identitas Proyek

- **Nama Proyek**: ZAZA
- **Jenis**: Full-stack E-Commerce Platform (Sports Retail)
- **Lokasi**: `C:\Users\MSI CYBORG\Desktop\labs\API-v1`
- **Backend Language**: Go 1.22+
- **Frontend**: Next.js 15 (App Router, TypeScript, TailwindCSS)
- **Arsitektur**: Clean Architecture (Handler → Usecase → Repository)
- **Module Name** (go.mod): `zaza`

---

## 🔧 Tech Stack — Backend

| Komponen | Teknologi |
|---|---|
| Language | Go 1.22+ |
| HTTP Router | `net/http` standard library (tidak pakai Fiber/Gin) |
| ORM | GORM v2 |
| Database Utama | PostgreSQL |
| Cache | Redis |
| Chat Storage | MongoDB |
| Auth | JWT (access + refresh token) |
| Payment | Midtrans (SNAP + Core API) |
| Logistik/Kurir | Biteship |
| File Storage | AWS S3 |
| Search | Elasticsearch |
| Email | Resend (primary) + SMTP (fallback) |
| Observability | OpenTelemetry |
| Migrasi DB | golang-migrate (file SQL manual) |
| Validasi | go-playground/validator |

---

## 🔧 Tech Stack — Frontend (`/zaza-test-client`)

| Komponen | Teknologi |
|---|---|
| Framework | Next.js 15 (App Router) |
| Language | TypeScript |
| Styling | TailwindCSS |
| State | React hooks (useState, useEffect) |
| API Client | Native fetch dengan JWT token dari cookie |

---

## ⚙️ Environment Penting

- **Backend port**: `8081` (bukan 8080 — bentrok dengan Apache di lokal)
- **Frontend port**: `3000` (default Next.js)
- **Backend base URL**: `http://localhost:8081`
- **Frontend URL**: `http://localhost:3000` (dikonfigurasi di `.env` sebagai `FRONTEND_URL`)

---

## 📁 Struktur Folder

```
API-v1/
├── cmd/
│   ├── api/                  # Entry point utama (main.go)
│   ├── migrate/              # Tool CLI untuk menjalankan migrasi DB
│   ├── migrate_single/       # Migrasi satu file spesifik
│   ├── sync/                 # Job sinkronisasi Elasticsearch
│   ├── midtrans_test/        # Test payment gateway manual
│   └── testquery/            # Scratch queries debug
│
├── internal/
│   ├── bootstrap/            # Wiring semua dependency (DI manual)
│   │   ├── app.go            # ⭐ PUSAT WIRING: Repositories → Usecases → Handlers
│   │   └── router.go         # Definisi semua route HTTP
│   │
│   ├── config/               # Load .env (config.go)
│   ├── database/             # Koneksi Postgres, Redis, MongoDB
│   │
│   ├── domain/               # Layer terdalam — murni business rules
│   │   ├── entity/           # Struct domain (GORM models)
│   │   ├── repository/       # Interface repository (kontrak)
│   │   └── usecase/          # Interface usecase (kontrak)
│   │
│   ├── handler/
│   │   ├── http/             # HTTP Handlers (controller layer)
│   │   └── middleware/       # Auth JWT, CORS, rate limiter
│   │
│   ├── repository/
│   │   ├── postgres/         # Implementasi query PostgreSQL (GORM)
│   │   └── redis/            # Implementasi cache Redis
│   │
│   ├── usecase/              # Implementasi business logic
│   │
│   ├── infrastructure/
│   │   ├── chat/             # WebSocket Hub + Redis PubSub (horizontal scale)
│   │   └── notification/     # SSE Hub + WebSocket Hub + WebPush
│   │
│   └── pkg/                  # Shared utilities & clients
│       ├── apperror/         # Custom error types
│       ├── cache/            # Redis cache helpers
│       ├── cipher/           # PII encryption (AES untuk nama & phone user)
│       ├── currency/         # Exchange rate service
│       ├── jwt/              # JWT helper
│       ├── logistics/
│       │   └── biteship/     # Biteship API client
│       ├── mailer/           # Resend + SMTP mailer
│       ├── midtrans/         # Midtrans payment client + circuit breaker
│       ├── pdf/              # PDF generation (label, dll)
│       ├── resilience/       # Circuit breaker pattern
│       ├── response/         # Standard JSON response helper
│       ├── s3/               # AWS S3 client (presigned URL)
│       ├── search/           # Elasticsearch repository
│       ├── telemetry/        # OpenTelemetry setup
│       ├── validator/        # Custom validation
│       └── worker/           # Background jobs (email, search sync, delivery)
│
├── migrations/               # File SQL migrasi (golang-migrate format)
├── zaza-test-client/         # Frontend Next.js
│   └── src/app/              # Next.js App Router pages
│
├── gemini.md                 # Template coding standards (generic)
├── ZAZA_CONTEXT.md           # ⭐ FILE INI — konteks spesifik ZAZA
├── endpoint.md               # Dokumentasi endpoint API
├── Makefile                  # Shortcut perintah (run, migrate, dll)
└── docker-compose.yml        # PostgreSQL + Redis + MongoDB lokal
```

---

## 🏛️ Domain Entities (database tables)

Semua entitas ada di `internal/domain/entity/`. Berikut daftar lengkap dan fungsinya:

| Entity File | Deskripsi |
|---|---|
| `user.go` | User (customer, admin, staff). PII (name, phone) dienkripsi AES di DB. Role: `customer`, `admin`, `staff` |
| `product.go` | Produk (sepatu olahraga). Punya variant (size), images, category, soft delete |
| `order.go` | Order dengan lifecycle status lengkap. Punya Logistic Workflow fields |
| `affiliate.go` | Program afiliasi — Tier (Bronze/Silver/Gold), Referral, Payout |
| `cart.go` | Cart item (disimpan di Redis, bukan DB) |
| `address.go` | Alamat pengiriman customer |
| `voucher.go` | Voucher diskon (kode, tipe: fixed/percent, min purchase) |
| `review.go` | Review produk dari customer. Admin bisa reply |
| `notification.go` | Web notification (SSE) per user |
| `chat.go` | Chat antara customer dan admin (disimpan di MongoDB) |
| `banner.go` | Banner promosi homepage |
| `player.go` | "Featured Players" — atlet/ambassador brand |
| `refund.go` | Request refund dari customer |
| `broadcast.go` | Broadcast email ke semua user/subscriber |
| `broadcast_template.go` | Template untuk broadcast email |
| `order_evidence.go` | Foto bukti pengiriman oleh kurir/staff |
| `order_history.go` | Log perubahan status order |
| `order_notification.go` | Relasi notifikasi ke order |
| `push_subscription.go` | Web Push subscription (service worker) |
| `support.go` | Pesan support/CS dari customer |
| `newsletter.go` | Subscriber newsletter (email non-user) |
| `tax_config.go` | Konfigurasi pajak (PPN, dll) |
| `store_settings.go` | Pengaturan toko (nama, alamat, logo) |
| `locale.go` | Lokasi/area (untuk kalkulasi ongkir) |
| `wishlist.go` | Wishlist produk per user |
| `report.go` | Data laporan penjualan |

---

## 📦 Order Status Lifecycle

```
PENDING → ORDER → PICKING → READY_TO_PACK → PACKING → READY_FOR_PICKUP → IN_DELIVERY → DELIVERY → DONE
                                                                                                   ↓
                                                                                                CANCELED / REFUNDED
```

**Penjelasan Status:**
- `PENDING`: Order dibuat, menunggu pembayaran
- `ORDER`: Pembayaran berhasil dikonfirmasi Midtrans
- `PICKING`: Staff sedang mengambil barang dari rak (Logistic Workflow)
- `READY_TO_PACK`: Barang sudah dipick, siap dikemas
- `PACKING`: Staff sedang mengemas
- `READY_FOR_PICKUP`: Siap diambil kurir
- `IN_DELIVERY`: Kurir Biteship sudah pickup
- `DELIVERY`: Barang dalam perjalanan
- `DONE`: Barang diterima customer

---

## 👥 User Roles

| Role | Akses |
|---|---|
| `customer` | Belanja, kelola order sendiri, review, wishlist, affiliate |
| `admin` | Semua akses — kelola produk, order, user, voucher, broadcast |
| `staff` | Logistic Workflow — picking, packing, dispatch (terbatas) |

---

## 💳 Payment Flow

1. Customer checkout → `POST /api/v1/checkout`
2. Backend buat order di DB + request Midtrans SNAP token
3. Frontend tampilkan Midtrans SNAP popup
4. Customer bayar
5. **Midtrans kirim webhook** → `POST /api/v1/webhooks/midtrans`
6. Backend verifikasi signature, update status order → `ORDER`
7. Backend auto-allocate ke Biteship untuk buat pickup order
8. Email konfirmasi dikirim via Resend

---

## 🚚 Logistic Workflow (Warehouse Staff Flow)

1. **Picking**: Staff klaim order (assign ke diri sendiri), scan/pick item per item
2. **Packing**: Staff kemas, foto bukti upload ke S3
3. **Dispatch**: Admin/staff cetak label Biteship, kurir pickup
4. **Auto-reassign**: Background worker (5 detik) reassign order yang terlalu lama di picking

---

## 🤝 Affiliate System

- User daftar jadi affiliate → dapat `code` unik
- Bagikan link: `https://zaza.id/products?ref=CODE`
- Order via link tercatat sebagai referral
- Komisi otomatis masuk ke `balance` affiliate setelah order `DONE`
- Tier sistem: **BRONZE** (5%) → **SILVER** 11+ referral (7%) → **GOLD** 51+ referral (10%)
- Request payout via Bank/E-Wallet/Store Credit
- Admin approve/reject payout di dashboard

---

## 📡 Real-time Features

| Fitur | Teknologi |
|---|---|
| Chat customer-admin | WebSocket + Redis PubSub |
| Notifikasi order | SSE (Server-Sent Events) + WebSocket |
| Web Push | Web Push API (service worker) |

---

## 🔑 Standard Response Format

```json
// Sukses
{
  "success": true,
  "message": "data retrieved",
  "data": { ... },
  "meta": { "page": 1, "per_page": 10, "total": 100 }
}

// Error
{
  "success": false,
  "message": "validation failed",
  "errors": [{ "field": "email", "message": "required" }]
}
```

Response helper ada di: `internal/pkg/response/response.go`

---

## 🔒 Security

- **JWT Auth**: Access token (short-lived) + Refresh token (Redis)
- **Google OAuth**: Login via Google
- **PII Encryption**: `name` dan `phone` di tabel `users` dienkripsi AES-256 menggunakan `PII_MASTER_KEY` env var (lihat `internal/pkg/cipher/`)
- **GORM Hooks**: `BeforeSave` enkripsi, `AfterFind` dekripsi otomatis
- **TOTP/2FA**: Support Google Authenticator (kolom `totp_secret`, `totp_enabled`)
- **Circuit Breaker**: Midtrans + Biteship punya circuit breaker (`internal/pkg/resilience/`)

---

## 🗄️ Database Migrations

- **Tool**: `golang-migrate`
- **Format file**: `YYYYMMDDNNNNN_nama_migrasi.up.sql` + `.down.sql`
- **Lokasi**: `/migrations/`
- **Cara jalankan**:
  ```bash
  # Via Makefile
  make migrate-up
  
  # Atau langsung
  go run ./cmd/migrate/...
  ```
- **PENTING**: Semua migrasi harus idempotent (`IF NOT EXISTS`, `IF EXISTS`)

---

## 📊 Caching Strategy (Redis)

| Data | TTL | Keterangan |
|---|---|---|
| Produk detail | 5 menit | Invalidate saat update produk |
| Dashboard stats | 5 menit | Invalidate saat ada order/produk berubah |
| Cart | Session | Disimpan by `user_id` atau `session_id` |
| Exchange rates | 1 jam | Dari ExchangeRate API |
| Search suggestions | 10 menit | Dari Elasticsearch |
| JWT refresh token | 7 hari | Revoke on logout |

---

## 📧 Email System

- **Primary**: Resend (`internal/pkg/mailer/resend.go`)
- **Fallback**: SMTP (`internal/pkg/mailer/mailer.go`)
- **Queue**: Redis-backed email worker (`internal/pkg/worker/email_worker.go`) — reliable async delivery
- **Trigger events**: order konfirmasi, status update, broadcast, newsletter

---

## 🔍 Elasticsearch

- **Tujuan**: Full-text search produk (scalable hingga 10jt produk)
- **Sync strategy**: Dual-write async via Redis queue → Search Worker
- **Fallback**: Jika ES down, search fallback ke PostgreSQL LIKE query
- **Repo**: `internal/pkg/search/elasticsearch.go`

---

## 🏃 Background Workers

| Worker | Trigger | Fungsi |
|---|---|---|
| `OrderDeliveryCompletionWorker` | Ticker | Auto-complete order yang sudah delivery X hari |
| `LogisticsAutoReassign` | Ticker 5 detik | Reassign picking yang stale (terlalu lama) |
| `EmailWorker` | Redis queue | Kirim email antrian (reliable delivery) |
| `SearchWorker` | Redis queue | Sync perubahan produk ke Elasticsearch |

---

## 🧭 Aturan Vibecoding (Gaya Kerja)

1. **Backend port adalah 8081** — bukan 8080
2. **Jangan tanya permission** — langsung eksekusi jika sesuai standar
3. **Selalu handle error** — wrap dengan `fmt.Errorf("context: %w", err)`
4. **File < 100 baris** → berikan full file saat revisi
5. **File > 100 baris** → gunakan diff/snippet yang jelas
6. **Migrasi DB baru** → selalu tambahkan `IF NOT EXISTS` / `IF EXISTS`
7. **Saat tambah fitur baru** → wiring di `internal/bootstrap/app.go`
8. **Standard response** → gunakan `pkg/response` helper, jangan buat sendiri
9. **Prioritas konteks**: cek `internal/domain/entity/` dulu sebelum implementasi

---

## 📌 File-File Penting Yang Sering Diedit

| File | Alasan |
|---|---|
| `internal/bootstrap/app.go` | Wiring dependency baru (repo, usecase, handler) |
| `internal/bootstrap/router.go` | Tambah route baru |
| `internal/domain/entity/*.go` | Definisi struct domain |
| `internal/domain/usecase/*.go` | Interface kontrak business logic |
| `internal/domain/repository/*.go` | Interface kontrak database |
| `internal/usecase/*.go` | Implementasi business logic |
| `internal/repository/postgres/*.go` | Query ke PostgreSQL |
| `internal/handler/http/*.go` | HTTP handler (request/response) |
| `zaza-test-client/src/app/**` | Frontend pages (Next.js App Router) |
| `.env` | Config lokal (jangan di-commit) |

---

## 🗂️ Riwayat Fitur Yang Sudah Dibangun

| Fitur | Status | Catatan |
|---|---|---|
| Auth (Email + Google OAuth) | ✅ Done | JWT + Refresh token |
| Product Catalog + Variants | ✅ Done | Size, images, soft delete |
| Cart (Redis) | ✅ Done | Guest + authenticated |
| Checkout + Voucher | ✅ Done | Tax config, shipping calculation |
| Payment Midtrans | ✅ Done | SNAP + Webhook + idempotency |
| Order Management | ✅ Done | Full lifecycle status |
| Logistic Workflow | ✅ Done | Picking, Packing, Dispatch, Evidence upload S3 |
| Biteship Integration | ✅ Done | Auto-allocate, label print, tracking |
| Review System | ✅ Done | Verified purchase only, admin reply |
| Wishlist | ✅ Done | Per user |
| Notification (SSE + WS + Push) | ✅ Done | Real-time + Web Push |
| Chat (WS + Redis PubSub) | ✅ Done | Horizontal scalable |
| Broadcast Email | ✅ Done | Template + blast |
| Newsletter | ✅ Done | Subscribe/unsubscribe |
| Voucher System | ✅ Done | Fixed + percent discount |
| Refund System | ✅ Done | Request → Admin approve → Midtrans refund |
| Tax Configuration | ✅ Done | PPN configurable |
| Store Settings | ✅ Done | Nama toko, alamat, logo |
| S3 File Upload | ✅ Done | Presigned URL, evidence foto |
| Elasticsearch Search | ✅ Done | Full-text + autocomplete |
| Affiliate System | ✅ Done | Tier, referral tracking, payout |
| Report/Analytics | ✅ Done | Revenue, order, product stats |
| Support/CS Messaging | ✅ Done | Claim system untuk staff |
| Banner Management | ✅ Done | Homepage banner CRUD |
| Player/Ambassador | ✅ Done | Featured players |
| Currency Converter | ✅ Done | Multi-currency display |
| PII Encryption | ✅ Done | AES untuk nama + phone |
| TOTP/2FA | ✅ Done | Google Authenticator |
| OpenTelemetry | ✅ Done | Distributed tracing |
| Web Push Notification | ✅ Done | Service worker subscription |
| Staff Heartbeat | ✅ Done | Staff activity tracking |
