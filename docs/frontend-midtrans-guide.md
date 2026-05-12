# Midtrans Core API - Frontend Integration Guide

Dokumen ini menjelaskan cara Frontend berkomunikasi dengan Backend e-commerce ini untuk memproses pembayaran melalui **Midtrans Core API**.

Karena Core API memproses transaksi di-belakang-layar (Backend to Backend), **Frontend bertugas mengirimkan pilihan metode pembayaran** saat membuat Order, lalu memproses instruksi bayar (seperti menampilkan Virtual Account atau QR Code) dari response Backend.

---

## 🚀 Alur Kerja Utama (Flow)

1. User (Frontend) memilih produk & masuk ke halaman Checkout.
2. User memilih metode pembayaran (misal: Transfer BCA, GoPay).
3. Frontend mengirimkan request `POST /api/v1/orders` dengan data cart dan opsi pembayaran ke Backend.
4. Backend memproses Order, menembak Midtrans Core API, dan menyimpan data transaksi.
5. Backend mengembalikan response ke Frontend berisi URL Instruksi / Nomor Virtual Account.
6. Frontend menampilkan instruksi bayar.
7. Saat User membayar, Midtrans mengirim Webhook ke Backend.
8. Backend mengubah status Order menjadi `PAID`.
9. (Opsional) Frontend melakukan _polling_ status order secara berkala atau menggunakan WebSocket (jika ada) untuk mengupdate tampilan sukses.

---

## 💳 Metode Pembayaran yang Didukung (Payload)

Saat memanggil endpoint pembuatan Order, pastikan mengisi field `payment_method` dan instruksi spesifik (jika bank transfer) dengan format berikut:

### 1. Bank Transfer (Virtual Account)

Frontend membiarkan User memilih bank tujuan.

**Contoh Payload Request:**
```json
{
  "address_id": 12,
  "shipping_service": "JNE REG",
  "payment_method": "bank_transfer",
  "bank_transfer": "bca" // Dukungan: "bca", "bni", "bri", "mandiri", "permata"
}
```

**Contoh Handling Response Backend:**
Tergantung bank, Backend/Midtrans akan mengembalikan Nomor Virtual Account (VA) di dalam detail objek order. Frontend cukup mencari nomor VA (`va_number`) tersebut dan menampilkannya sebagai instruksi bayar:
_"Silakan transfer ke rekening Virtual Account BCA: 700123456789"_

### 2. GoPay

GoPay tidak membutuhkan Virtual Account, melainkan mengembalikan *Deeplink URL* atau *QR Code URL* untuk diarahkan ke App Gojek pemesan.

**Contoh Payload Request:**
```json
{
  "address_id": 12,
  "shipping_service": "JNE REG",
  "payment_method": "gopay"
}
```

**Handling Response Backend:**
Cek respon. Midtrans biasanya mengembalikan struktur `actions` (berisi URL untuk deeplink/QR). Jika Backend meneruskannya, arahkan User ke `generate-qr-code-url` atau redirect otomatis jika dari Mobile (menggunakan *Deeplink Gojek App*).

### 3. QRIS

Metode pembayaran universal yang bisa diserahkan untuk semua E-Wallet lokal.

**Contoh Payload Request:**
```json
{
  "address_id": 12,
  "shipping_service": "JNE REG",
  "payment_method": "qris"
}
```

**Handling Response Backend:**
Sama seperti GoPay, tapi response API umumnya akan berupa image url / raw QR code data yang harus dijadikan image di aplikasi Web/Mobile untuk di-scan secara fisik melalui HP user yang lain, atau didownload.

---

## 🛠 Panduan Keamanan (PENTING!)
- **JANGAN PERNAH** menyimpan `ServerKey` Midtrans di kode Frontend (Web/Mobile App). Server key hanya hidup murni di Backend.
- Jika kelak Anda mengimplementasikan tipe `credit_card`, Frontend WAJIB mengambil *"Card Token"* dahulu langsung ke API Midtrans UI/Library (Midtrans.js), kemudikan kirimkan _Token_ tersebut ke Backend. Backend kita JANGAN PERNAH menyentuh Nomor CC Asli secara mentah untuk menghindari audit ketat PCI-DSS.

---

## 🔍 Cara Mensimulasikan Pembayaran di Sandbox (Development)

1. Buat order menggunakan langkah di atas.
2. Dapatkan Virtual Account Number dari response API order.
3. Kunjungi **[Midtrans Simulator](https://simulator.sandbox.midtrans.com/)**
4. Pilih metode pembayaran yang ingin di-simulasikan kembarannya (Cth: BCA Virtual Account).
5. Masukkan Nomor VA yang didapat.
6. Tekan tombol **Inquire** lalu **Pay**.
7. Cek endpoint detail Order API Backend, status Order-nya pasti berubah dari `PENDING` otomatis menjadi `PAID` berkat Webhook Backend!
