package middleware

import (
	"net"
	"net/http"

	chi_middleware "github.com/go-chi/chi/v5/middleware"
)

type ClientIPOptions struct {
	// 지정하면 해당 헤더(예: "CF-Connecting-IP", "X-Real-IP")를 우선 사용
	TrustedHeader string
	// TrustedHeader가 비어있을 때 사용. 빈 슬라이스면 자동으로 RemoteAddr만 사용(안전한 기본값)
	// Docker / Nginx 리버스 프록시 유저: ["127.0.0.1/32", "172.16.0.0/12"] 등의 사설 네트워크 대역 입력.
	TrustIPs []string
}

func ClientIP(opts ClientIPOptions) func(http.Handler) http.Handler {
	if opts.TrustedHeader != "" {
		return chi_middleware.ClientIPFromHeader(opts.TrustedHeader, opts.TrustIPs...)
	}
	// TrustIPs가 비어 있으면 자동으로 RemoteAddr만 신뢰하고,
	// CIDR이 들어있으면 해당 프록시에서 온 XFF만 신뢰함!
	return chi_middleware.ClientIPFromXFF(opts.TrustIPs...)
}

func GetClientIP(r *http.Request) string {
	if ip := chi_middleware.GetClientIP(r.Context()); ip != "" {
		return ip
	}
	if host, _, err := net.SplitHostPort(r.RemoteAddr); err != nil {
		return host
	}
	return r.RemoteAddr
}
