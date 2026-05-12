package middleware

import "net/http"

func SecurityHeaders(isProduction bool) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        // 1. Mencegah Clickjacking
        w.Header().Set("X-Frame-Options", "DENY")
        
        // 2. Mencegah Browser menebak tipe file (MIME Sniffing)
        w.Header().Set("X-Content-Type-Options", "nosniff")
        
        // 3. Filter XSS (Meskipun browser modern sudah punya CSP)
        w.Header().Set("X-XSS-Protection", "1; mode=block")
        
        // 4. Kebijakan Referrer (Keamanan privasi data URL)
        w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
        
        // 5. Content Security Policy (Disesuaikan)
        // 'self' berarti hanya boleh dari domain sendiri
        w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self'; object-src 'none';")

        // 6. Matikan fitur sensor yang tidak perlu
        w.Header().Set("Permissions-Policy", "geolocation=(), microphone=(), camera=()")

        // 7. HSTS (Hanya aktifkan jika sudah menggunakan HTTPS)
        if isProduction {
			w.Header().Set("Strict-Transport-Security", "max-age=63072000; includeSubDomains; preload")
		}
        
        next.ServeHTTP(w, r)
    })
	}
}
