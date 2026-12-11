// Package metrics exposes Prometheus metrics for the WeKnowXD server.
package metrics

import (
	"log"
	"net/http"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/shirou/gopsutil/v3/cpu"
)

var (
	cpuGauge = promauto.NewGauge(prometheus.GaugeOpts{
		Name: "whoknows_cpu_load_percent",
		Help: "Current load of the CPU in percent.",
	})
	responseCounter = promauto.NewCounter(prometheus.CounterOpts{
		Name: "whoknows_http_responses_total",
		Help: "The count of HTTP responses sent.",
	})
	requestDuration = promauto.NewHistogram(prometheus.HistogramOpts{
		Name:    "whoknows_request_duration_milliseconds",
		Help:    "Request duration distribution.",
		Buckets: []float64{5, 10, 25, 50, 100, 250, 500, 1000, 2500, 5000},
	})
)

// Middleware measures every request to the site.
func Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		if p, err := cpu.Percent(0, false); err == nil && len(p) > 0 {
			cpuGauge.Set(p[0])
		}

		next.ServeHTTP(w, r)

		responseCounter.Inc()
		requestDuration.Observe(float64(time.Since(start).Microseconds()) / 1000)
	})
}

// StartServer serves /metrics on its own port, separate from the site.
func StartServer(addr string) {
	mux := http.NewServeMux()
	mux.Handle("/metrics", promhttp.Handler())
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Println("metrics server stopped:", err)
	}
}
