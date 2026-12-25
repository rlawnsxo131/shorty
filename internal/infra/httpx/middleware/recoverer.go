package middleware

import (
	"log/slog"
	"net/http"
	"runtime/debug"
)

func Recoverer(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ww := wrapResponseWriter(w, r.ProtoMajor)
		defer func() {
			if err := recover(); err != nil {
				// 의도된 연결 중단 신호는 로그를 남기지 않고 net/http 서버로 그대로 전파
				if err == http.ErrAbortHandler {
					panic(err)
				}

				slog.ErrorContext(r.Context(), "server crash(panic) recovered",
					slog.String("request_id", GetRequestID(r.Context())),
					slog.Any("error", err),
					slog.String("stack", string(debug.Stack())),
				)

				// 이미 상태 코드가 기록되었거나, 본문(Bytes) 데이터가 나갔거나, Flush 등으로 헤더가 전송된 경우
				if ww.Status() != 0 || ww.BytesWritten() > 0 {
					return
				}

				// 101 Switching Protocols로 전환된 웹소켓 연결인 경우 웹소켓 핸들러 내부에서 패닉이 나면 HTTP 응답을 보내면 안됨
				if r.Header.Get("Upgrade") == "websocket" {
					return
				}

				ww.Header().Set("Content-Type", "application/json")
				ww.WriteHeader(http.StatusInternalServerError)
				_, _ = ww.Write([]byte(`{"statusCode":"Internal Server Error","data":{"error":{"message":"Internal Server Error"}}}`))
			}
		}()

		next.ServeHTTP(ww, r)
	})
}
