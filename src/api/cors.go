package api

import (
	"log/slog"
	"net/http"
)

const (
	CorsMethods = "GET, POST, OPTIONS"
	CorsHeaders = "Content-Type"
	CorsMaxAge  = "86400" // 24h
)

// Top-level middleware to add CORS headers and handle OPTIONS preflight requests
func (a *api) corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		slog.Debug("request",
			"remote", r.RemoteAddr,
			"uri", r.RequestURI,
			"method", r.Method)

		w.Header().Set("Access-Control-Allow-Origin", a.config.CorsOrigins)
		w.Header().Set("Access-Control-Allow-Methods", CorsMethods)
		w.Header().Set("Access-Control-Allow-Headers", CorsHeaders)
		w.Header().Set("Access-Control-Max-Age", CorsMaxAge)
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}
