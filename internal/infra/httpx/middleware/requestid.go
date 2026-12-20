package middleware

import (
	"context"
	"net/http"

	"github.com/google/uuid"
)

var _requestIDCtxKey = newContextKey("requestid")

func RequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestID := uuid.Must(uuid.NewV7()).String()

		w.Header().Set("X-Request-ID", requestID)
		next.ServeHTTP(w, withRequestID(r, requestID))
	})
}

func withRequestID(r *http.Request, requestID string) *http.Request {
	r = r.WithContext(context.WithValue(r.Context(), _requestIDCtxKey, requestID))
	return r
}

func GetRequestID(ctx context.Context) string {
	requestID, _ := ctx.Value(_requestIDCtxKey).(string)
	return requestID
}
