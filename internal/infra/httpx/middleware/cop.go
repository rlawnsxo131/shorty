package middleware

import (
	"fmt"
	"net/http"
)

type COPOptions struct {
	TrustedOrigins []string
}

func COP(opts COPOptions) func(next http.Handler) http.Handler {
	cop := http.NewCrossOriginProtection()

	for _, origin := range opts.TrustedOrigins {
		// 형식: "scheme://host[:port]" (ex: "https://localhost:3000", "https://example.com")
		// 끝에 슬래시(/)나 와일드카드(*)는 허용되지 않으며, 잘못된 형식이면 에러를 반환함
		if err := cop.AddTrustedOrigin(origin); err != nil {
			panic(fmt.Sprintf("invalid trusted origin %q: %v", origin, err))
		}
	}

	return func(next http.Handler) http.Handler {
		return cop.Handler(next)
	}
}
