package middleware

import (
	"context"
	"crypto/rand"
	"fmt"
	"net/http"
	"sync/atomic"
	"time"
)

var _traceIdCtxKey = newContextKey("traceid")

func TraceId(next http.Handler) http.Handler {
	var reqCounter atomic.Uint64

	// 서버 기동 시 OS 커널 난수(4바이트)를 사용해 8자리 고유 접두사를 1회 사전 생성
	// 쿠버네티스(k8s) 멀티 포드 환경에서도 포드 간 ID 충돌을 원천 방지
	var randBuf [4]byte
	_, _ = rand.Read(randBuf[:])
	serverPrefix := fmt.Sprintf("%08x", randBuf)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		traceId := r.Header.Get("X-Trace-ID")
		if traceId == "" {
			traceId = r.Header.Get("X-Request-ID")
		}

		if traceId == "" || len(traceId) > 64 {
			// 무거운 sync.Mutex 락을 잡지 않고, CPU 하드웨어 단에서 지원하는 원자적(Atomic) 연산으로 카운트
			// 대규모 트래픽(초당 수십만 요청)이 몰려 멀티스레드가 동시에 진입해도 Race Condition(경합)과 병목이 없음
			currentCount := reqCounter.Add(1)

			// 시간(ms 단위 16진수) + 서버접두사 + 원자적 카운터 조합
			// 문자열 결합 오버헤드를 막기 위해 단순 포맷 규칙 적용
			nowHex := fmt.Sprintf("%x", time.Now().UnixMilli())
			traceId = fmt.Sprintf("%s-%s-%06x", nowHex, serverPrefix, currentCount&0xffffff)
		}

		w.Header().Set("X-Trace-Id", traceId)

		next.ServeHTTP(w, withTraceId(r, traceId))
	})
}

func withTraceId(r *http.Request, traceId string) *http.Request {
	r = r.WithContext(context.WithValue(r.Context(), _traceIdCtxKey, traceId))
	return r
}

func GetTraceId(ctx context.Context) string {
	if traceId, _ := ctx.Value(_traceIdCtxKey).(string); traceId != "" {
		return traceId
	}
	return ""
}
