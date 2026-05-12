package entity

import "time"

// UserPreference menyimpan preferensi mata uang user.
type UserPreference struct {
	UserID    int64     `json:"user_id" db:"user_id"`
	Currency  string    `json:"currency" db:"currency"`
	Country   string    `json:"country" db:"country"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

// FXRate menyimpan kurs mata uang yang digunakan untuk konversi harga.
type FXRate struct {
	FromCurrency string    `json:"from_currency" db:"from_currency"`
	ToCurrency   string    `json:"to_currency" db:"to_currency"`
	Rate         float64   `json:"rate" db:"rate"`
	UpdatedAt    time.Time `json:"updated_at" db:"updated_at"`
}

// Country merepresentasikan opsi negara yang didukung.
type Country struct {
	Code string `json:"code"`
	Name string `json:"name"`
	Flag string `json:"flag"`
}

// Currency merepresentasikan mata uang yang didukung.
type Currency struct {
	Code   string `json:"code"`
	Name   string `json:"name"`
	Symbol string `json:"symbol"`
}

// SupportedCurrencies mendefinisikan mata uang yang didukung ZAZA.
var SupportedCurrencies = []Currency{
	{Code: "IDR", Name: "Indonesian Rupiah", Symbol: "Rp"},
	{Code: "USD", Name: "US Dollar", Symbol: "$"},
}

// SupportedCountries mendefinisikan negara yang didukung ZAZA.
var SupportedCountries = []Country{
	{Code: "ID", Name: "Indonesia", Flag: "🇮🇩"},
	{Code: "US", Name: "United States", Flag: "🇺🇸"},
	{Code: "SG", Name: "Singapore", Flag: "🇸🇬"},
	{Code: "MY", Name: "Malaysia", Flag: "🇲🇾"},
	{Code: "AU", Name: "Australia", Flag: "🇦🇺"},
	{Code: "GB", Name: "United Kingdom", Flag: "🇬🇧"},
}
