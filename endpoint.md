# Dokumentasi Endpoint ZAZA E-Commerce

Berikut adalah daftar lengkap endpoint backend (Go API) dan frontend (Next.js) dari sistem ZAZA E-Commerce.

---

## 1. Backend API Endpoints (Go)
*Base URL: `http://localhost:8081/api/v1`*

### Authentication & Users
| Method | URL | Deskripsi |
|---|---|---|
| POST | `/auth/register` | Register user baru |
| POST | `/auth/login` | Login user (kembalikan JWT Token) |
| POST | `/auth/verify-email` | Verifikasi email user |
| GET | `/auth/me` | Dapatkan profil user saat ini |
| GET | `/auth/google` | Redirect ke Google OAuth |
| GET | `/auth/google/callback`| Callback dari Google OAuth |

### Products & Catalog
| Method | URL | Deskripsi |
|---|---|---|
| GET | `/products` | Daftar produk (public, dengan filter, search, pagination) |
| GET | `/products/{slug}` | Detail produk berdasarkan slug |
| GET | `/catalog/categories` | Daftar lengkap kategori produk aktif |

### Cart & Checkout
| Method | URL | Deskripsi |
|---|---|---|
| GET | `/cart` | Ambil data keranjang user/guest |
| POST | `/cart` | Tambah produk ke keranjang |
| PUT | `/cart/{id}` | Update kuantitas item di keranjang |
| DELETE | `/cart/{id}` | Hapus item dari keranjang |
| GET | `/checkout/shipping/rates` | Cek ongkos kirim (terintegrasi Biteship) |
| POST | `/checkout/process` | Proses checkout menjadi Order |
| GET | `/taxes` | Dapatkan persentase pajak (PPN) aktif saat ini |
| GET | `/currency/rates` | Dapatkan nilai tukar mata uang terbaru (IDR ke USD) |

### Orders & Logistics
| Method | URL | Deskripsi |
|---|---|---|
| GET | `/orders` | Riwayat pesanan user |
| GET | `/orders/{id}` | Detail pesanan spesifik |
| GET | `/track/{order_number}`| Tracking pengiriman pesanan (guest-accessible) |
| GET | `/logistics/areas` | Pencarian area pengiriman (provinsi/kota/kecamatan) |
| GET | `/checkout/order-status/{number}` | Polling status pesanan secara live (success/pending) |

### Payments & Refunds
| Method | URL | Deskripsi |
|---|---|---|
| GET | `/refunds` | Cek status refund untuk customer |
| POST | `/refunds/request` | Mengajukan permintaan pengembalian dana (refund) |

### Reviews & Wishlist
| Method | URL | Deskripsi |
|---|---|---|
| GET | `/products/{id}/reviews`| Dapatkan list ulasan suatu produk |
| POST | `/me/reviews` | Buat ulasan produk (butuh Auth) |
| GET | `/wishlist` | Mengambil daftar produk di wishlist user |
| POST | `/wishlist` | Menambahkan produk ke wishlist |
| DELETE | `/wishlist/{id}` | Menghapus produk dari wishlist |

### Notifications & Chat
| Method | URL | Deskripsi |
|---|---|---|
| GET | `/notifications` | Dapatkan inbox notifikasi |
| GET | `/notifications/unread-count`| Menghitung jumlah notifikasi yang belum dibaca |
| GET | `/ws/notifications` | Websocket endpoint untuk notifikasi realtime |
| GET | `/ws/chat` | Websocket endpoint untuk live chat dengan CS |

### Webhooks
| Method | URL | Deskripsi |
|---|---|---|
| POST | `/payments/midtrans-webhook`| Menerima update status bayar (notification) dari Midtrans |
| POST | `/webhooks/biteship` | Menerima pembaruan resi / tracking dari Biteship |
| POST | `/webhooks/resend` | Menerima update status pengiriman email dari Resend |

### Admin Operational (Membutuhkan Token Admin/Staff)
| Method | URL | Deskripsi |
|---|---|---|
| GET | `/admin/stats` | Statistik dashboard admin (Total Penjualan, User, dll) |
| GET | `/admin/orders` | Manajemen seluruh pesanan (semua user) |
| PATCH | `/admin/orders/{id}/status`| Update status logistik pesanan |
| POST | `/admin/orders/{id}/allocate-biteship`| Request pickup kurir via Biteship secara otomatis |
| GET | `/admin/products` | Manajemen katalog produk (termasuk produk inactive) |
| POST | `/admin/products` | Buat produk baru |
| PUT | `/admin/products/{id}` | Update informasi dan stok produk |
| PATCH| `/admin/products/{id}/status`| Mengaktifkan/menonaktifkan produk |
| POST | `/admin/categories` | Buat kategori baru |
| POST | `/admin/broadcasts` | Mengirim pesan promosi massal (email/wa) ke user |
| GET | `/admin/refunds` | Manajemen pengajuan pengembalian dana pengguna |

---

## 2. Frontend Endpoints (Next.js)
*Base URL: `http://localhost:3000` (atau URL domain utama di Production)*

| URL (Path) | Deskripsi Halamaan |
|---|---|
| `/` | Landing page / Halaman Utama Store |
| `/login` | Halaman login untuk Customer |
| `/register` | Halaman pendaftaran Customer baru |
| `/admin-login` | Halaman login khusus Admin & Staff |
| `/products` | Katalog produk publik untuk berbelanja |
| `/products/[slug]`| Halaman detail spesifik sebuah produk |
| `/cart` | Halaman keranjang belanja |
| `/checkout` | Halaman penyelesaian pesanan & pembayaran (dengan Midtrans Snap) |
| `/customer` | Dashboard member (profil, alamat, riwayat transaksi) |
| `/orders/[id]` | Nota/Receipt detail sebuah pesanan |
| `/track` | Halaman pencarian resi publik |
| `/wishlist` | Halaman daftar produk yang disukai (Wishlist) |
| `/chat` | Halaman Customer Service Live Chat |
| `/notifications` | Inbox berisi pesan dan update pesanan |
| `/oauth-callback` | Handler transisi setelah login via Google/Facebook |
| `/review` | Halaman formulir pengisian Ulasan Barang |
| `/account-deactivated` | Layar peringatan jika akun user di-banned / suspended |
| `/admin` | Main Dashboard Admin (Statistik, Grafik) |
| `/admin/catalog` | Area Admin: Tambah, edit, dan manajemen stok/produk |
| `/admin/orders` | Area Admin: Manajemen pesanan & pickup pengiriman |
| `/admin/refunds` | Area Admin: Approval dan tolak pengembalian dana |
| `/staff` | Dashboard Khusus Staff (akses terbatas) |
