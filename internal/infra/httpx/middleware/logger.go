package middleware

import (
	"context"
	"log/slog"
	"net/http"
	"net/url"
	"time"

	"github.com/go-chi/chi/v5"
	chi_middleware "github.com/go-chi/chi/v5/middleware"
	"github.com/rlawnsxo131/shorty/internal/infra/logger"
)

var _loggerCtxKey = newContextKey("logger")

type LoggerOptions struct {
	IgnorePaths []string
}

func Logger(opts LoggerOptions) func(next http.Handler) http.Handler {
	l := logger.New(logger.Options{
		Level: slog.LevelInfo,
		Type:  "http_request",
	})

	ignoreMap := make(map[string]struct{}, len(opts.IgnorePaths))
	for _, p := range opts.IgnorePaths {
		ignoreMap[p] = struct{}{}
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ww := wrapResponseWriter(w, r.ProtoMajor)
			start := time.Now()
			entry := &LogEntry{
				l:  l,
				r:  r,
				ww: ww,
			}

			defer func() {
				// /ping/name 은 로깅하고싶고, /ping/{id} 는 로깅제외 하고싶은 경우를 대비
				// 실제 요청 경로 일치 여부 확인
				if _, ok := ignoreMap[r.URL.Path]; ok {
					return
				}
				// 라우트 패턴(/ping/{id}) 일치 여부 확인
				if rctx := chi.RouteContext(r.Context()); rctx != nil {
					if _, ok := ignoreMap[rctx.RoutePattern()]; ok {
						return
					}
				}
				entry.write(start)
			}()

			next.ServeHTTP(ww, withLogEntry(r, entry))
		})
	}

}

type LogEntry struct {
	l     *slog.Logger
	r     *http.Request
	ww    chi_middleware.WrapResponseWriter
	extra []slog.Attr
}

func (e *LogEntry) write(start time.Time) {
	// 로그 레벨이 info 보다 낮으면, 로그를 남기지 않음
	if !e.l.Enabled(e.r.Context(), slog.LevelInfo) {
		return
	}

	query, err := url.QueryUnescape(e.r.URL.RawQuery)
	if err != nil {
		query = e.r.URL.RawQuery
	}

	var routePattern string
	rctx := chi.RouteContext(e.r.Context())
	if rctx != nil {
		routePattern = rctx.RoutePattern()
	}

	attrs := make([]slog.Attr, 0, 11+len(e.extra))

	attrs = append(attrs,
		slog.String("request_id", GetRequestID(e.r.Context())),
		slog.Int("status", e.ww.Status()),
		slog.String("method", e.r.Method),
		slog.String("host", e.r.Host),
		slog.String("path", e.r.URL.Path),
		slog.String("route_pattern", routePattern),
		slog.String("query", query),
		slog.String("client_ip", GetClientIP(e.r)),
		slog.String("user_agent", e.r.UserAgent()),
		slog.Int("byte", e.ww.BytesWritten()),
		slog.Duration("latency", time.Since(start)),
	)
	attrs = append(attrs, e.extra...)

	e.l.LogAttrs(e.r.Context(), slog.LevelInfo, "", attrs...)
}

// go routine 내부에서 Add 를 호출하지 않는다는 전제하에 lock 을 잡지 않는다
func (e *LogEntry) Add(attrs ...slog.Attr) {
	// 로그 레벨이 info 보다 낮으면, 로그를 남기지 않음
	if !e.l.Enabled(e.r.Context(), slog.LevelInfo) {
		return
	}

	// 기존 슬라이스의 여유 공간이 부족하면, 필요한 크기만큼 단 한 번만 확장
	needed := len(attrs)
	available := cap(e.extra) - len(e.extra)

	if available < needed {
		newExtra := make([]slog.Attr, len(e.extra), len(e.extra)+needed)
		copy(newExtra, e.extra)
		e.extra = newExtra
	}

	// 루프를 돌며 개별 append 하지 않고, 슬라이스를 한 번에 결합하는게 속도가 가장 빠름
	e.extra = append(e.extra, attrs...)
}

func withLogEntry(r *http.Request, entry *LogEntry) *http.Request {
	r = r.WithContext(context.WithValue(r.Context(), _loggerCtxKey, entry))
	return r
}

func GetLogEntry(ctx context.Context) *LogEntry {
	if entry, _ := ctx.Value(_loggerCtxKey).(*LogEntry); entry != nil {
		return entry
	}
	return nil
}
