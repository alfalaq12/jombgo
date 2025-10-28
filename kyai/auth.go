package kyai

import (
	"fmt"
	"net/http"
)

// AuthMiddleware validasi token di header
func AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := r.Header.Get("X-Jombgo-Token")

		if token != "bupati123" {
			http.Error(w, "🚫 Dilarang masuk tanpa izin Kyai!", http.StatusUnauthorized)
			return
		}

		fmt.Println("✅ Kyai: Token diterima, lanjutkan perjalanan.")
		next.ServeHTTP(w, r)
	})
}
