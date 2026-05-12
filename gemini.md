# Metadata
name: Go E-Commerce RESTful API
description: Skill untuk membangun RESTful API E-Commerce dengan Go yang clean, scalable, secure, dan well-tested

---

## Overview

Skill ini mendefinisikan standar dan best practice untuk membangun RESTful API E-Commerce menggunakan Go. Setiap kode yang dihasilkan harus mengutamakan **clean code**, **readability**, **maintainability**, **scalability**, **performance**, **security**, **konsistensi**, dan **dokumentasi yang baik**.

---

## Tech Stack

- **Language**: Go 1.22+
- **Framework**: Fiber v2 / Gin
- **ORM**: GORM
- **Database**: PostgreSQL
- **Cache**: Redis
- **Auth**: JWT (access token + refresh token)
- **Migration**: golang-migrate
- **Validation**: go-playground/validator
- **Logging**: zerolog / zap
- **Testing**: testify + gomock
- **Docs**: Swagger (swaggo)
- **Container**: Docker + Docker Compose

---

## Project Structure

```
ecommerce-api/
├── cmd/
│   └── api/
│       └── main.go              # Entry point
├── internal/
│   ├── config/
│   │   └── config.go            # Load env & config
│   ├── domain/
│   │   ├── entity/              # Struct domain (User, Product, Order, dll)
│   │   ├── repository/          # Interface repository
│   │   └── usecase/             # Interface usecase/service
│   ├── handler/
│   │   ├── http/                # HTTP handler (controller)
│   │   └── middleware/          # Auth, logging, rate limiter, dll
│   ├── repository/
│   │   └── postgres/            # Implementasi repository
│   ├── usecase/                 # Implementasi business logic
│   └── pkg/
│       ├── response/            # Standard response helper
│       ├── jwt/                 # JWT helper
│       ├── hash/                # Bcrypt helper
│       ├── validator/           # Custom validator
│       └── logger/              # Logger setup
├── migrations/                  # SQL migration files
├── docs/                        # Swagger docs (auto-generated)
├── tests/
│   ├── unit/                    # Unit tests
│   └── integration/             # Integration tests
├── docker/
│   ├── Dockerfile
│   └── docker-compose.yml
├── .env.example
├── Makefile
├── go.mod
├── go.sum
└── README.md
```

> Gunakan **Clean Architecture**: Handler → Usecase → Repository. Dependency mengalir dari luar ke dalam, bukan sebaliknya.

---

## Clean Code Principles

### Naming Convention
- Package: lowercase, singkat, tidak pakai underscore (`userrepo`, bukan `user_repo`)
- Struct & Interface: PascalCase (`UserRepository`, `OrderUsecase`)
- Fungsi/Method: PascalCase untuk exported, camelCase untuk internal
- Variable: camelCase yang deskriptif (`userID`, bukan `uid` atau `u`)
- Konstanta: PascalCase atau ALL_CAPS untuk grup enum

```go
// ✅ Good
type UserRepository interface {
    FindByID(ctx context.Context, id int64) (*entity.User, error)
    FindByEmail(ctx context.Context, email string) (*entity.User, error)
}

// ❌ Bad
type UserRepo interface {
    Get(id int64) (*entity.User, error)
    GetByMail(e string) (*entity.User, error)
}
```

### Single Responsibility
Setiap file/struct/fungsi hanya punya satu tanggung jawab. Handler hanya handle HTTP, usecase hanya handle business logic.

### Error Handling
- Selalu handle error, jangan diabaikan
- Buat custom error type untuk domain error
- Wrap error dengan context menggunakan `fmt.Errorf("...: %w", err)`

```go
// Custom domain error
type AppError struct {
    Code    int
    Message string
    Err     error
}

func (e *AppError) Error() string {
    return e.Message
}

func (e *AppError) Unwrap() error {
    return e.Err
}

// Penggunaan
var ErrProductNotFound = &AppError{Code: 404, Message: "product not found"}
var ErrInsufficientStock = &AppError{Code: 422, Message: "insufficient stock"}
```

---

## API Design Standards

### Base URL
```
/api/v1
```

### Endpoint Naming
- Gunakan **noun**, bukan verb
- Lowercase, kebab-case

```
✅ GET    /api/v1/products
✅ GET    /api/v1/products/:id
✅ POST   /api/v1/products
✅ PUT    /api/v1/products/:id
✅ DELETE /api/v1/products/:id
✅ GET    /api/v1/orders/:id/items

❌ GET    /api/v1/getProducts
❌ POST   /api/v1/createProduct
```

### HTTP Status Code
```
200 OK           → GET sukses, PUT sukses
201 Created      → POST sukses buat resource baru
204 No Content   → DELETE sukses
400 Bad Request  → Input validation gagal
401 Unauthorized → Token tidak ada / expired
403 Forbidden    → Tidak punya akses
404 Not Found    → Resource tidak ditemukan
409 Conflict     → Duplikat data
422 Unprocessable→ Business logic error (stok habis, dll)
500 Internal     → Error server
```

### Standard Response Format

```go
// Response sukses
{
  "success": true,
  "message": "products retrieved successfully",
  "data": { ... },
  "meta": {           // untuk pagination
    "page": 1,
    "per_page": 10,
    "total": 100,
    "total_pages": 10
  }
}

// Response error
{
  "success": false,
  "message": "validation failed",
  "errors": [
    { "field": "email", "message": "email is required" }
  ]
}
```

```go
// pkg/response/response.go
package response

import "github.com/gofiber/fiber/v2"

type Response struct {
    Success bool        `json:"success"`
    Message string      `json:"message"`
    Data    interface{} `json:"data,omitempty"`
    Errors  interface{} `json:"errors,omitempty"`
    Meta    *Meta       `json:"meta,omitempty"`
}

type Meta struct {
    Page       int   `json:"page"`
    PerPage    int   `json:"per_page"`
    Total      int64 `json:"total"`
    TotalPages int   `json:"total_pages"`
}

func Success(c *fiber.Ctx, statusCode int, message string, data interface{}) error {
    return c.Status(statusCode).JSON(Response{
        Success: true,
        Message: message,
        Data:    data,
    })
}

func Error(c *fiber.Ctx, statusCode int, message string, errors interface{}) error {
    return c.Status(statusCode).JSON(Response{
        Success: false,
        Message: message,
        Errors:  errors,
    })
}
```

---

## Domain Entities (E-Commerce)

```go
// Entitas utama yang harus ada:
// - User (customer & admin)
// - Product
// - Category
// - Cart & CartItem
// - Order & OrderItem
// - Payment
// - Address

// Contoh entity Product
type Product struct {
    ID          int64     `json:"id" gorm:"primaryKey"`
    Name        string    `json:"name" gorm:"not null"`
    Slug        string    `json:"slug" gorm:"uniqueIndex;not null"`
    Description string    `json:"description"`
    Price       float64   `json:"price" gorm:"not null"`
    Stock       int       `json:"stock" gorm:"not null;default:0"`
    CategoryID  int64     `json:"category_id"`
    Category    Category  `json:"category,omitempty" gorm:"foreignKey:CategoryID"`
    Images      []ProductImage `json:"images,omitempty"`
    IsActive    bool      `json:"is_active" gorm:"default:true"`
    CreatedAt   time.Time `json:"created_at"`
    UpdatedAt   time.Time `json:"updated_at"`
    DeletedAt   gorm.DeletedAt `json:"-" gorm:"index"` // soft delete
}
```

---

## Security Standards

### Authentication & Authorization
- Gunakan **JWT** dengan access token (15 menit) + refresh token (7 hari)
- Store refresh token di Redis
- Middleware auth wajib untuk semua endpoint yang butuh login
- Role-based access: `customer`, `admin`

```go
// Middleware contoh
func AuthMiddleware(jwtService jwt.Service) fiber.Handler {
    return func(c *fiber.Ctx) error {
        token := extractToken(c)
        if token == "" {
            return response.Error(c, 401, "unauthorized", nil)
        }

        claims, err := jwtService.ValidateToken(token)
        if err != nil {
            return response.Error(c, 401, "invalid or expired token", nil)
        }

        c.Locals("userID", claims.UserID)
        c.Locals("role", claims.Role)
        return c.Next()
    }
}
```

### Input Validation
- Selalu validasi input dengan `go-playground/validator`
- Sanitasi input untuk mencegah SQL Injection (GORM sudah handle, tapi tetap hati-hati raw query)
- Batasi ukuran request body

### Password
- Hash password dengan **bcrypt** (cost minimal 12)
- Jangan pernah log atau return password

### Rate Limiting
- Implementasi rate limiter di middleware untuk semua endpoint
- Endpoint auth (login/register) lebih ketat

### HTTPS & Headers
- Selalu gunakan HTTPS di production
- Set security headers: `X-Content-Type-Options`, `X-Frame-Options`, `Content-Security-Policy`

---

## Performance Standards

### Database
- Selalu pakai index untuk field yang sering di-query (`email`, `slug`, `order_status`)
- Gunakan **pagination** untuk semua list endpoint (default 10, max 100)
- Hindari N+1 query — gunakan `Preload` atau `JOIN` dengan bijak
- Gunakan **connection pooling** (set `MaxOpenConns`, `MaxIdleConns`)

### Caching
- Cache data yang sering dibaca tapi jarang berubah (kategori, detail produk) menggunakan Redis
- Set TTL yang tepat
- Invalidate cache ketika data berubah

```go
// Contoh cache pattern
func (u *productUsecase) FindByID(ctx context.Context, id int64) (*entity.Product, error) {
    cacheKey := fmt.Sprintf("product:%d", id)
    
    // cek cache dulu
    cached, err := u.cache.Get(ctx, cacheKey)
    if err == nil {
        var product entity.Product
        json.Unmarshal([]byte(cached), &product)
        return &product, nil
    }
    
    // ambil dari DB
    product, err := u.productRepo.FindByID(ctx, id)
    if err != nil {
        return nil, err
    }
    
    // simpan ke cache
    data, _ := json.Marshal(product)
    u.cache.Set(ctx, cacheKey, data, 5*time.Minute)
    
    return product, nil
}
```

### Context
- Selalu pass `context.Context` ke semua operasi DB dan HTTP call
- Gunakan deadline/timeout untuk mencegah operasi berjalan terlalu lama

---

## Testing Standards

### Unit Test
- Test setiap usecase secara terisolasi menggunakan **mock repository**
- Gunakan `testify/assert` dan `gomock`
- Naming: `TestFunctionName_Scenario_ExpectedResult`

```go
// tests/unit/usecase/product_usecase_test.go
func TestProductUsecase_FindByID_Success(t *testing.T) {
    ctrl := gomock.NewController(t)
    defer ctrl.Finish()

    mockRepo := mocks.NewMockProductRepository(ctrl)
    usecase := NewProductUsecase(mockRepo, nil)

    expected := &entity.Product{ID: 1, Name: "Laptop"}
    mockRepo.EXPECT().FindByID(gomock.Any(), int64(1)).Return(expected, nil)

    result, err := usecase.FindByID(context.Background(), 1)

    assert.NoError(t, err)
    assert.Equal(t, expected.Name, result.Name)
}

func TestProductUsecase_FindByID_NotFound(t *testing.T) {
    // ... test when product not found
}
```

### Integration Test
- Test endpoint HTTP menggunakan database test (bukan mock)
- Gunakan **test database** terpisah
- Reset data sebelum/sesudah test

```go
// tests/integration/product_handler_test.go
func TestProductHandler_GetByID_Integration(t *testing.T) {
    app := setupTestApp() // setup fiber + DB test
    
    // seed data
    product := seedProduct(t)
    
    req := httptest.NewRequest("GET", fmt.Sprintf("/api/v1/products/%d", product.ID), nil)
    resp, _ := app.Test(req)
    
    assert.Equal(t, 200, resp.StatusCode)
    // ... assert response body
}
```

### Coverage Target
- Unit test: minimal **80% coverage**
- Semua happy path dan error path harus di-test

---

## Documentation Standards

### README.md (Wajib berisi)
```markdown
# E-Commerce API

Deskripsi singkat project.

## Tech Stack
## Prerequisites
## Installation & Setup
## Environment Variables (.env.example)
## Running the Application
## Running Tests
## API Documentation
## Project Structure
## Deployment
## Contributing
```

### Code Comments
- Komentar **seperlunya** — kode yang baik harus self-explanatory
- Wajib komentar untuk: logic yang kompleks, workaround, business rule yang tidak obvious
- Semua exported function/struct wajib punya **godoc comment**

```go
// ✅ Godoc untuk exported function
// CreateOrder memproses pembuatan order baru.
// Fungsi ini akan memvalidasi stok produk, menghitung total harga,
// dan mengurangi stok secara atomik menggunakan database transaction.
func (u *orderUsecase) CreateOrder(ctx context.Context, req *dto.CreateOrderRequest) (*entity.Order, error) {
    // ...
}

// ✅ Komentar untuk business rule yang tidak obvious
// Stok dikurangi di sini, bukan di payment callback,
// untuk mencegah overselling saat concurrent orders.
if err := u.productRepo.DecrementStock(ctx, tx, item.ProductID, item.Qty); err != nil {
    return nil, err
}

// ❌ Komentar tidak perlu
// Loop semua items
for _, item := range items {
    // ...
}
```

### Swagger / OpenAPI
- Generate docs otomatis dengan `swaggo/swag`
- Setiap handler wajib punya anotasi swagger
- Tersedia di `/api/docs` (non-production only)

---

## Makefile Commands

```makefile
run:          ## Run development server
build:        ## Build binary
test:         ## Run all tests
test-unit:    ## Run unit tests only
test-integration: ## Run integration tests
test-coverage:## Run tests with coverage report
migrate-up:   ## Run database migrations
migrate-down: ## Rollback migrations
swagger:      ## Generate swagger docs
lint:         ## Run golangci-lint
docker-up:    ## Start docker compose
docker-down:  ## Stop docker compose
```

---

## Environment Variables

```env
# App
APP_ENV=development
APP_PORT=8080

# Database
DB_HOST=localhost
DB_PORT=5432
DB_NAME=ecommerce_db
DB_USER=postgres
DB_PASSWORD=secret
DB_MAX_OPEN_CONNS=25
DB_MAX_IDLE_CONNS=10

# Redis
REDIS_HOST=localhost
REDIS_PORT=6379
REDIS_PASSWORD=

# JWT
JWT_SECRET=your-super-secret-key
JWT_ACCESS_EXPIRY=15m
JWT_REFRESH_EXPIRY=168h

# Rate Limit
RATE_LIMIT_MAX=100
RATE_LIMIT_EXPIRY=1m
```

---

## Vibecoding Protocol (Fast Mode)

Untuk mendukung sesi **Vibecoding** yang cepat dan akurat (terutama dengan model Flash), AI harus mengikuti aturan berikut:

### Interaction Style
- **Be Concise**: Jawaban harus padat, langsung ke solusi teknik, dan minim basa-basi.
- **Proactive Optimization**: Jika saya minta buat fitur/fix, langsung cek file terkait dan sarankan optimasi jika ada bad practice.
- **Full File vs Snippet**: Untuk file di bawah 100 baris, berikan full file agar copy-paste lebih mudah. Untuk file besar, gunakan diff atau snippet yang jelas.

### Technical Decision Making
- **Minimal Questions**: Jangan tanya "apakah boleh saya buat folder X?". Jika folder itu sesuai standar `internal/`, langsung buat saja.
- **Error Handing Only**: Jangan abaikan error. Jika ada kode yang beresiko, langsung tambahkan error handling tanpa perlu diminta.
- **Context Pinning**: Prioritaskan konteks dari `internal/domain` untuk memastikan business logic selalu sinkron.

### Command Execution
- **Run Proactively**: Jika kode baru butuh test atau migrasi, tawarkan atau langsung jalankan perintah `go run` atau `make` yang relevan.
- **Port Awareness**: Ingat bahwa backend berjalan di port **8081** (bukan 8080 karena bentrok dengan Apache).