package metrics

// import (
// 	"net/http"
// 	"regexp"
// )

// type Metrics struct {
// 	Registry *prometheus.Registry
// }

// func NewMetrics() *Metrics {
// 	reg := prometheus.NewRegistry()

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
