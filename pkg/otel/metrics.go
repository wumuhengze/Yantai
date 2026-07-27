package otel

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// ---------------------------------------------------------------------------
// Metrics
// ---------------------------------------------------------------------------

// Labels used across all metrics.
const (
	metricsLabelMethod = "method"
	metricsLabelPath   = "path"
	metricsLabelStatus = "status"
)

var (
	httpRequestsTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "Total number of HTTP requests processed.",
		},
		[]string{metricsLabelMethod, metricsLabelPath, metricsLabelStatus},
	)

	httpRequestDuration = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "http_request_duration_seconds",
			Help:    "Duration of HTTP requests in seconds.",
			Buckets: prometheus.DefBuckets, // .005, .01, .025, .05, .1, .25, .5, 1, 2.5, 5, 10
		},
		[]string{metricsLabelMethod, metricsLabelPath},
	)
)

func init() {
	prometheus.MustRegister(httpRequestsTotal)
	prometheus.MustRegister(httpRequestDuration)
}

// ---------------------------------------------------------------------------
// Metrics middleware
// ---------------------------------------------------------------------------

// Metrics returns a Gin middleware that records:
//   - http_requests_total (counter, labels: method, path, status)
//   - http_request_duration_seconds (histogram, labels: method, path)
//
// Mount it before (or after) Tracing() to get both observability signals.
//
// Usage:
//
//	r := gin.Default()
//	r.Use(otel.Tracing())
//	r.Use(otel.Metrics())
func Metrics() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		// Determine the path label. Prefer the route pattern (e.g.
		// "/api/v1/users/:id") to avoid unbounded label cardinality.
		path := c.FullPath()
		if path == "" {
			path = "unknown"
		}

		c.Next()

		status := strconv.Itoa(c.Writer.Status())
		method := c.Request.Method

		httpRequestsTotal.WithLabelValues(method, path, status).Inc()
		httpRequestDuration.WithLabelValues(method, path).Observe(time.Since(start).Seconds())
	}
}

// ---------------------------------------------------------------------------
// Metrics handler
// ---------------------------------------------------------------------------

// MetricsHandler returns an http.Handler that exposes Prometheus metrics
// at the standard /metrics endpoint.
//
// Mount it via Gin:
//
//	app := gin.Default()
//	app.GET("/metrics", gin.WrapH(otel.MetricsHandler()))
//
// Or with a standard http.ServeMux:
//
//	mux := http.NewServeMux()
//	mux.Handle("/metrics", otel.MetricsHandler())
func MetricsHandler() http.Handler {
	return promhttp.Handler()
}
