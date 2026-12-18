package metrics

// import (
// 	"net/http"
// 	"regexp"
// )

// type Metrics struct {
// 	Registry *prometheus.Registry
// }

// func NewMetrics() *Metrics {
// // 커스텀 레지스트리 생성
// 	reg := prometheus.NewRegistry()
// // 기본 런타임/프로세스 컬렉터 등록
// 	reg.MustRegister(
// 		collectors.NewGoCollector(
// 			collectors.WithGoCollectorRuntimeMetrics(
// 				collectors.GoRuntimeMetricsRule{
// 					Matcher: regexp.MustCompile(`^(/sched/latencies:seconds|/sync/mutex/wait/total:seconds)$`),
// 				},
// 			),
// 		),
// 		collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}),
// 	)
// 3. 공식 추천 방식: promauto.With(reg)로 생성과 동시에 커스텀 레지스트리에 등록
// opsProcessed := promauto.With(reg).NewCounter(prometheus.CounterOpts{
// 	Name: "myapp_processed_ops_total",
// 	Help: "The total number of processed events",
// })

// // 4. 메트릭 값 증가
// opsProcessed.Inc()
//
// 	return &Metrics{
// 		Registry: reg,
// 	}
// }

// func (m *Metrics) Handler() http.Handler {
// 	mux := http.NewServeMux()
// 	mux.Handle("/metrics", promhttp.HandlerFor(
// 		m.Registry,
// 		promhttp.HandlerOpts{
// 			EnableOpenMetrics: true,
// 		},
// 	))
// 	return mux
// }

// 쓸땐?
// metrics := telemetry.NewMetrics()
// metricSrv := httpx.NewServer(metrics.Handler(), "9090")
