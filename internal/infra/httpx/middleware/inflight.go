package middleware

import "net/http"

type InFlightTracker interface {
	IncHTTPInFlight()
	DecHTTPInFlight()
}

// InFlight는 현재 서버가 처리 중인 동시 HTTP 요청 수를 추적
func InFlight(tracker InFlightTracker) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			tracker.IncHTTPInFlight()
			defer tracker.DecHTTPInFlight()

			next.ServeHTTP(w, r)
		})
	}
}
