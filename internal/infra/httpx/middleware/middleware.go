package middleware

import (
	"net/http"

	chi_middleware "github.com/go-chi/chi/v5/middleware"
)

const _middlewareCtxPrefix = "internal/infra/httpx/middleware"

type contextKey struct {
	prefix string
	name   string
}

func newContextKey(name string) *contextKey {
	return &contextKey{_middlewareCtxPrefix, name}
}

func (k *contextKey) String() string {
	return k.prefix + ":" + k.name
}

// chi 의 NewWrapResponseWriter 중복을 막는다
func wrapResponseWriter(w http.ResponseWriter, protoMajor int) chi_middleware.WrapResponseWriter {
	if ww, ok := w.(chi_middleware.WrapResponseWriter); ok {
		return ww
	}
	return chi_middleware.NewWrapResponseWriter(w, protoMajor)
}

// example usage
// r.Use(middleware.RequestID)
// r.Use(middleware.ClientIP(middleware.ClientIPOptions{
// 	TrustIPs: []string{"127.0.0.1/32", "::1/128"},
// }))
// // prometheus 지표 측정
// r.Use(middleware.InFlight(metrics))
// r.Use(middleware.ObserveRequest(metrics, middleware.ObserveRequestOptions{
// 	IgnorePaths: []string{"/health", "/metrics"},
// }))
// r.Use(middleware.Logger(middleware.LoggerOptions{
// 	IgnorePaths: []string{"/health"},
// }))
// r.Use(middleware.CORS(middleware.CorsOptions{
// 	AllowedOrigins: []string{"http://localhost:8082"},
// 	AllowedMethods: []string{
// 		http.MethodOptions,
// 		http.MethodGet,
// 		http.MethodPost,
// 		http.MethodPut,
// 		http.MethodPatch,
// 		http.MethodDelete,
// 	},
// 	AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
// 	ExposedHeaders:   []string{"Link"},
// 	AllowCredentials: true,
// 	MaxAge:           300,
// }))
// r.Use(middleware.COP(middleware.COPOptions{
// 	TrustedOrigins: []string{"https://localhost:8080", "https://localhost:8081", "https://localhost:8082"},
// }))
// r.Use(middleware.Recoverer)
// r.Use(middleware.Timeout(time.Second * 10))
