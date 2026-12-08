package middleware

import (
	"net/http"

	chi_middleware "github.com/go-chi/chi/v5/middleware"
)

type ClientIPOptions struct {
	TrustIPs []string
}

func ClientIP(opts ClientIPOptions) func(http.Handler) http.Handler {
	return chi_middleware.ClientIPFromXFF(
		opts.TrustIPs...,
	)
}

func GetClientIP(r *http.Request) string {
	ip := chi_middleware.GetClientIP(r.Context())
	if ip == "" {
		ip = r.RemoteAddr
	}
	return ip
}
