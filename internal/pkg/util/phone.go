package util

import "strings"

// NormalizePhone membersihkan nomor telepon dari karakter non-digit
// dan menstandarisasi format agar konsisten di seluruh aplikasi.
func NormalizePhone(phone string) string {
	// Hapus spasi dan tanda baca umum
	phone = strings.ReplaceAll(phone, " ", "")
	phone = strings.ReplaceAll(phone, "-", "")
	phone = strings.ReplaceAll(phone, "(", "")
	phone = strings.ReplaceAll(phone, ")", "")
	phone = strings.ReplaceAll(phone, "+", "")

	// Jika dimulai dengan 0, ubah ke 62
	if strings.HasPrefix(phone, "0") {
		phone = "62" + phone[1:]
	}

	return phone
}
