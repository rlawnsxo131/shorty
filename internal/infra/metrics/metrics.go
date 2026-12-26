package metrics

import (
	"database/sql"
	"net/http"
	"regexp"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

type Metrics struct {
	Registry *prometheus.Registry

	httpRequestDuration *prometheus.HistogramVec
	httpResponseSize    *prometheus.HistogramVec

	// 라벨이 필요 없는 단일 지표에는 더 효율적(vector 사용안함)
	// ex) 서버 전체 동시 요청 수, 현재 연결된 웹소켓 총수, 메모리 캐시 크기 등 라벨 없이 단일 숫자 하나만 추적할 때
	httpRequestsInFlight prometheus.Gauge
}

func New() *Metrics {
	// 커스텀 레지스트리 생성
	reg := prometheus.NewRegistry()

	// 기본 런타임/프로세스 컬렉터 등록
	reg.MustRegister(
		collectors.NewGoCollector(
			collectors.WithGoCollectorRuntimeMetrics(
				collectors.MetricsScheduler, // /sched/latencies:seconds, /sched/goroutines:goroutines 등 포함
				collectors.MetricsMemory,    // /memory/classes/heap/* 세부 메모리 지표 포함
				collectors.MetricsGC,        // /gc/cycles/*, /gc/limiter/* 등 GC 핵심 지표 포함
				collectors.GoRuntimeMetricsRule{
					// 프리셋에 빠진 뮤텍스 경합 및 GC CPU 점유율만 명시적으로 추가
					Matcher: regexp.MustCompile(`^(/sync/mutex/wait/total:seconds|/cpu/classes/gc/total:cpu-seconds)$`),
				},
			),
		),
		collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}),
	)

	// 메트릭 객체 생성과 커스텀 레지스트리(reg) 등록(MustRegister)을 한 번에 처리해 주는 팩토리(Factory)를 반환
	factory := promauto.With(reg)

	return &Metrics{
		Registry: reg,
		httpRequestDuration: factory.NewHistogramVec(
			prometheus.HistogramOpts{
				Name:    "http_request_duration_seconds",
				Help:    "Duration of HTTP requests in seconds",
				Buckets: prometheus.DefBuckets,
			},
			[]string{"method", "route", "status"}, // 라벨 정의
		),
		httpResponseSize: factory.NewHistogramVec(
			prometheus.HistogramOpts{
				Name: "http_response_size_bytes",
				Help: "Size of HTTP responses in bytes",
				// 100B ~ 10MB 범위 (100B, 1KB, 10KB, 100KB, 1MB, 10MB)
				Buckets: prometheus.ExponentialBuckets(100, 10, 6),
			},
			[]string{"method", "route", "status"},
		),
		// 현재 처리중인 http 요청 개수
		httpRequestsInFlight: factory.NewGauge(
			prometheus.GaugeOpts{
				Name: "http_requests_in_flight",
				Help: "Current number of HTTP requests being served",
			},
		),
	}
}

// InFlightTracker 인터페이스 구현 (httpx.InFlight 미들웨어용)
func (m *Metrics) IncHTTPInFlight() {
	m.httpRequestsInFlight.Inc()
}
func (m *Metrics) DecHTTPInFlight() {
	m.httpRequestsInFlight.Dec()
}

// RequestObserver 인터페이스 구현 (httpx.ObserveRequest 미들웨어용)
type HTTPRequestObservation struct {
	Method   string
	Route    string
	Status   string
	Duration time.Duration
	Bytes    int
}

func (m *Metrics) ObserveHTTPRequest(obs HTTPRequestObservation) {
	m.httpRequestDuration.
		WithLabelValues(obs.Method, obs.Route, obs.Status).
		Observe(obs.Duration.Seconds())

	m.httpResponseSize.
		WithLabelValues(obs.Method, obs.Route, obs.Status).
		Observe(float64(obs.Bytes))
}

// DB 커넥션 풀 메트릭 등록
func (m *Metrics) RegisterDBStats(db *sql.DB, dbName string) error {
	return m.Registry.Register(collectors.NewDBStatsCollector(db, dbName))
}

func (m *Metrics) Handler(path string) http.Handler {
	mux := http.NewServeMux()
	mux.Handle(path, promhttp.HandlerFor(
		m.Registry,
		promhttp.HandlerOpts{
			EnableOpenMetrics:   true,
			Timeout:             5 * time.Second, // 수집 시간 제한
			MaxRequestsInFlight: 5,               // 동시 스크래핑 개수 제한
		},
	))
	return mux
}
