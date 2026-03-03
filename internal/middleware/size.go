package middleware

import (
	"net/http"
)

const maxBodySize = 1 << 20 // 1 MB

// RequestSizeLimit limits request bodies to 1 MB.
func RequestSizeLimit(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, maxBodySize)
		next.ServeHTTP(w, r)
	})
}
