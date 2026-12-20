package middleware

import (
	"log/slog"
	"net/http"
	"runtime/debug"

	chi_middleware "github.com/go-chi/chi/v5/middleware"
)

func Recoverer(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				slog.ErrorContext(r.Context(), "server crash(panic) recovered",
					slog.String("request_id", GetRequestID(r.Context())),
					slog.Any("error", err),
					slog.String("stack", string(debug.Stack())),
				)

				// 이미 상태 코드가 기록되었거나, 본문(Bytes) 데이터가 나갔거나, Flush 등으로 헤더가 전송된 경우
				if ww, ok := w.(chi_middleware.WrapResponseWriter); ok {
					if ww.Status() != 0 || ww.BytesWritten() > 0 {
						return
					}
				}

				// 101 Switching Protocols로 전환된 웹소켓 연결인 경우 웹소켓 핸들러 내부에서 패닉이 나면 HTTP 응답을 보내면 안됨
				if r.Header.Get("Upgrade") == "websocket" {
					return
				}

				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusInternalServerError)
				_, _ = w.Write([]byte(`{"statusCode":"Internal Server Error","data":{"error":{"message":"Internal Server Error"}}}`))
			}
		}()

		next.ServeHTTP(w, r)
	})
}
