package middleware

import (
	"net/http"
	"time"

	chi_middleware "github.com/go-chi/chi/v5/middleware"
)

// r.Context()를 deadline 을 건다
// deadline 초과 후 handler 가 반환됐을때 아직 응답 전이면 504 를 write
func Timeout(timeout time.Duration) func(next http.Handler) http.Handler {
	return chi_middleware.Timeout(timeout)
}
