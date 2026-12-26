package middleware

import (
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/rlawnsxo131/shorty/internal/infra/metrics"
)

type RequestObserver interface {
	ObserveHTTPRequest(obs metrics.HTTPRequestObservation)
}

type ObserveRequestOptions struct {
	IgnorePaths []string
}

func ObserveRequest(observer RequestObserver, opts ObserveRequestOptions) func(next http.Handler) http.Handler {
	ignoreMap := make(map[string]struct{}, len(opts.IgnorePaths))
	for _, p := range opts.IgnorePaths {
		ignoreMap[p] = struct{}{}
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			ww := wrapResponseWriter(w, r.ProtoMajor)

			defer func() {
				// 실제 요청 경로 일치 여부 확인
				if _, ok := ignoreMap[r.URL.Path]; ok {
					return
				}

				var route string
				if rctx := chi.RouteContext(r.Context()); rctx != nil {
					route = rctx.RoutePattern()
				}
				// 라우트 패턴(/ping/{id}) 일치 여부 확인
				if route != "" {
					if _, ok := ignoreMap[route]; ok {
						return
					}
				}

				// WriteHeader 미호출 시 기본 200 OK
				status := ww.Status()
				if status == 0 {
					status = http.StatusOK
				}

				// 라우터 매칭 실패로 인한 404(/* 또는 빈 패턴)는 "not_found"로 통일
				if status == http.StatusNotFound {
					route = "not_found"
				} else if route == "" {
					route = "unknown"
				}

				observer.ObserveHTTPRequest(
					metrics.HTTPRequestObservation{
						Method:   normalizeMethod(r.Method),
						Route:    route,
						Status:   statusToString(status),
						Duration: time.Since(start),
						Bytes:    ww.BytesWritten(),
					},
				)
			}()

			next.ServeHTTP(ww, r)
		})
	}
}

// 비표준/악의적 HTTP 메서드로 인한 Prometheus 라벨 카디널리티 폭발을 방지
func normalizeMethod(method string) string {
	switch method {
	case http.MethodGet,
		http.MethodPost,
		http.MethodPut,
		http.MethodPatch,
		http.MethodDelete,
		http.MethodOptions,
		http.MethodHead:
		return method
	default:
		return "OTHER"
	}
}

// 주요 HTTP 상태 코드에 대한 힙 메모리 할당(strconv.Itoa)을 방지
func statusToString(code int) string {
	switch code {
	case http.StatusOK:
		return "200"
	case http.StatusCreated:
		return "201"
	case http.StatusNoContent:
		return "204"
	case http.StatusBadRequest:
		return "400"
	case http.StatusUnauthorized:
		return "401"
	case http.StatusForbidden:
		return "403"
	case http.StatusNotFound:
		return "404"
	case http.StatusConflict:
		return "409"
	case http.StatusUnprocessableEntity:
		return "422"
	case http.StatusTooManyRequests:
		return "429"
	case http.StatusInternalServerError:
		return "500"
	case http.StatusBadGateway:
		return "502"
	case http.StatusServiceUnavailable:
		return "503"
	case http.StatusGatewayTimeout:
		return "504"
	default:
		return strconv.Itoa(code)
	}
}
