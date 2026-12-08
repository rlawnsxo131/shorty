package middleware

import (
	"net/http"
)

const (
	// secure 적용시에만 동작(운영시 사용)
	// _sidKey = "__Host-sid"
	_sidKey = "sid"
)

// @TODO store 받아야함
func Authenticator() func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			cookie, err := r.Cookie(_sidKey)
			if err != nil || cookie.Value == "" {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusUnauthorized)
				_, _ = w.Write([]byte(`{"statusCode":"Unauthorized","data":{"error":{"message":"Unauthorized"}}}`))
			}

			// sess, ok := store.Get(cookie.Value)
			// if !ok {
			// 	http.Error(w, "Unauthorized: 유효하지 않거나 만료된 세션입니다", http.StatusUnauthorized)
			// 	return
			// }

			// 검증된 사용자 ID를 요청 Context에 주입
			// ctx := context.WithValue(r.Context(), userIDContextKey, sess.UserID)
			// next.ServeHTTP(w, r.WithContext(ctx))
			next.ServeHTTP(w, r)
		})
	}
}
