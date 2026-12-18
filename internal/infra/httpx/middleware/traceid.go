package middleware

import (
	"context"
	"net/http"

	"github.com/google/uuid"
)

var _traceIDCtxKey = newContextKey("traceid")

func TraceID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		traceID := uuid.Must(uuid.NewV7()).String()

		w.Header().Set("X-Trace-ID", traceID)
		next.ServeHTTP(w, withTraceID(r, traceID))
	})
}

func withTraceID(r *http.Request, traceID string) *http.Request {
	r = r.WithContext(context.WithValue(r.Context(), _traceIDCtxKey, traceID))
	return r
}

func GetTraceID(ctx context.Context) string {
	if traceID, _ := ctx.Value(_traceIDCtxKey).(string); traceID != "" {
		return traceID
	}
	return ""
}
