package middleware

const _middlewarePrefix = "internal/infra/server/middleware"

type contextKey struct {
	prefix string
	name   string
}

func newContextKey(name string) *contextKey {
	return &contextKey{_middlewarePrefix, name}
}

func (k *contextKey) String() string {
	return k.prefix + ":" + k.name
}

// example usage
// r.Use(middleware.TraceId)
// r.Use(middleware.ClientIP(
// "127.0.0.1/32", // 로컬 개발 환경용 루프백 (IPv4)
// "::1/128",      // 로컬 개발 환경용 루프백 (IPv6)
// //ex)
// //"10.0.0.0/8",     // AWS VPC 기본 내부 사설망 대역
// //"172.16.0.0/12",  // AWS ECS, EKS(도커 CNI) 사설 대역
// //"192.168.0.0/16", // 일반 사설 네트워크 대역
// ))
// r.Use(middleware.Logger(middleware.LoggerOptions{
// IgnorePaths: []string{"/health"},
// }))
// r.Use(middleware.Recoverer)
// r.Use(middleware.CORS(middleware.CorsOptions{
// AllowedOrigins: []string{"https://localhost:*"},
// AllowedMethods: []string{
// http.MethodOptions,
// http.MethodGet,
// http.MethodPost,
// http.MethodPut,
// http.MethodPatch,
// http.MethodDelete,
// },
// AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
// ExposedHeaders:   []string{"Link"},
// AllowCredentials: false,
// MaxAge:           300,
// }))
// r.Use(middleware.COP(&middleware.COPOptions{
// TrustedOrigins: []string{"https://localhost:8080", "https://localhost:8081"},
// }))
