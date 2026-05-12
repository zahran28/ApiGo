package password

import (
	"golang.org/x/crypto/bcrypt"
)

// Hash mengubah password plain text menjadi hash bcrypt.
// Digunakan saat proses REGISTER atau UPDATE PASSWORD.
func Hash(pw string) (string, error) {
	// Cost 12 adalah standar enterprise (lebih kuat dari default, tetap performant).
	bytes, err := bcrypt.GenerateFromPassword([]byte(pw), 12)
	if err != nil {
		return "", err
	}
	return string(bytes), nil
}

// Check membandingkan password plain dari user dengan hash yang ada di database.
// Digunakan saat proses LOGIN.
func Check(pw, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(pw))
	// Jika nil, berarti password cocok
	return err == nil
}
