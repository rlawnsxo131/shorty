package middleware

import (
	"net/http"
	"time"

	chi_middleware "github.com/go-chi/chi/v5/middleware"
)

// r.Context()를 만료(Canceled)시키고 504 Gateway Timeout 상태 코드를 반환
func Timeout(timeout time.Duration) func(next http.Handler) http.Handler {
	return chi_middleware.Timeout(timeout)
}
