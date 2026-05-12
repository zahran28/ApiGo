.PHONY: run build test lint swagger

## run: Jalankan development server
run:
	go run cmd/api/main.go

## build: Build binary ke folder bin/
build:
	go build -o bin/api cmd/api/main.go

## test: Jalankan semua tests
test:
	go test ./... -v -race

## test: jalankan sebagian unit
test-unit:
	go test ./tests/unit/... -v -race


## test-coverage: Jalankan tests dengan coverage report
test-coverage:
	go test ./... -coverprofile=coverage.out
	go tool cover -func=coverage.out

## vet: Jalankan go vet untuk static analysis
vet:
	go vet ./...

## lint: Jalankan golangci-lint (pastikan sudah terinstall)
lint:
	golangci-lint run ./...

## swagger: Generate swagger documentation
swagger:
	swag init -g cmd/api/main.go -o docs

## tidy: Bersihkan dependencies
tidy:
	go mod tidy

## migrate-up: Menjalankan file schema migrasi ke database yang aktif di .env
migrate-up:
	migrate -path migrations -database "${DB_DSN}" up

## migrate-down: Me-rollback 1 step migrasi terakhir
migrate-down:
	migrate -path migrations -database "${DB_DSN}" down 1

## migrate-status: Menampilkan status/versi migrasi saat ini
migrate-status:
	migrate -path migrations -database "${DB_DSN}" version

## migrate-create: Membuat file migrasi baru (penggunaan: make migrate-create name=create_users_table)
migrate-create:
	migrate create -ext sql -dir migrations -seq $(name)

## clean: Hapus binary dan file generated
clean:
	rm -rf bin/ coverage.out

## search: Jalankan Elasticsearch (Native)
search:
	./run-elastic.bat


Implementation Plan: Secure Multi-Item Checkout & Race Condition Handling
The checkout flow currently lacks real integration and is vulnerable to race conditions where multiple users could oversell the same stock.

Proposed Changes
1. Repository Consistency & Locking
[MODIFY] 
product/repository.go
Refactor the repository to use *gorm.DB instead of *sql.DB to align with the rest of the enterprise stack.
Implement GetByIDForUpdate(ctx, id) which uses .Raw("SELECT * FROM products WHERE id = ? FOR UPDATE", id) or .Set("gorm:query_option", "FOR UPDATE").
This ensures that while one user is checking out, no other user can modify that product's stock.
2. Secure Order & Payment Logic
[MODIFY] 
order_usecase.go
Update 
CreateOrderFromCart
 to use the transaction object (txRepo) to fetch products ForUpdate.
This creates a critical section where stock is read, validated, and decremented atomically.
Map all order.Items to the payment charge request.
[MODIFY] 
payment_usecase.go
Map order.Items to midtrans.ItemDetails. This ensures the payment gateway reflects all items and quantities correctly.
3. Frontend Checkout Integration
[MODIFY] 
CheckoutPage.tsx
Connect to 
useCart
 to display real items in the side summary.
Update 
handleCheckout
 to call POST /api/order.
Redirect to Midtrans redirect_url if the order is successfully created.
Security & Reliability Standards
Wait-Free Consistency: Using SELECT FOR UPDATE ensures that even under high concurrency, stock values remain correct.
Atomic JSON: Since size stock is in a JSON column, the "Lock -> Read -> Update -> Unlock" pattern provided by pessimistic locking is the safest way to handle it without complex SQL expressions.
Transaction Isolation: All DB changes (Order creation + Stock deduction + Cart clearing) will happen in one ACID transaction.
Verification Plan
Concurrency Test: Simulate 2 simultaneous checkouts for the last item in stock. One must succeed, and the other must fail with an "insufficient stock" error.
Multi-Item Verification: Verify Midtrans UI shows 2+ items with correct sub-prices and grand total.
Accuracy: Verify product stock in the database decreases exactly by the ordered quantity.