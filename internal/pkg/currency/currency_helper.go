package currency

	import (
		"golang.org/x/text/language"
		"golang.org/x/text/message"
	)

	// FormatIDR formats a float64 amount into a string with Rp prefix,
	// using comma (,) as thousands separator and dot (.) as decimal separator.
	// Example: 15500.05 -> "Rp 15,500.05"
	func FormatIDR(amount float64) string {
		p := message.NewPrinter(language.English)
		return p.Sprintf("Rp %.2f", amount)
	}

	// FormatUSD formats a float64 amount into a string with $ prefix.
	// Example: 0.95 -> "$0.95"
	func FormatUSD(amount float64) string {
		p := message.NewPrinter(language.English)
		return p.Sprintf("$%.2f", amount)
	}
