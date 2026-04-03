package middleware

import (
	"strconv"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
	RequestTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "pos_requests_total",
			Help: "Total number of requests processed by POS.",
		},
		[]string{"status_code"},
	)
	DelayApplied = promauto.NewHistogram(
		prometheus.HistogramOpts{
			Name:    "pos_delay_applied_seconds",
			Help:    "Histogram of delays applied to requests in seconds.",
			Buckets: []float64{0.1, 0.5, 1, 5, 10, 30, 60, 120, 300},
		},
	)
	ForwardErrors = promauto.NewCounter(
		prometheus.CounterOpts{
			Name: "pos_forward_errors_total",
			Help: "Total number of errors encountered while proxying requests.",
		},
	)
)

// RecordMetrics records metrics for a given request.
func RecordMetrics(statusCode int, delayDuration time.Duration) {
	RequestTotal.WithLabelValues(strconv.Itoa(statusCode)).Inc()
	DelayApplied.Observe(delayDuration.Seconds())
}

// RecordError records an upstream forwarding error.
func RecordError() {
	ForwardErrors.Inc()
}
