package metrics

import (
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
	// HTTP metrics
	HTTPRequestsTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "http_requests_total",
		Help: "Total number of HTTP requests",
	}, []string{"method", "path", "status"})

	HTTPRequestDuration = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "http_request_duration_seconds",
		Help:    "HTTP request latency in seconds",
		Buckets: prometheus.DefBuckets,
	}, []string{"method", "path"})

	HTTPRequestsInFlight = promauto.NewGauge(prometheus.GaugeOpts{
		Name: "http_requests_in_flight",
		Help: "Current number of in-flight HTTP requests",
	})

	// Business metrics — Agent Tasks
	AgentTasksTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "agent_tasks_total",
		Help: "Total agent tasks started by type",
	}, []string{"agent_type"})

	AgentTaskDuration = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "agent_task_duration_seconds",
		Help:    "Agent task execution duration in seconds",
		Buckets: []float64{0.5, 1, 2, 5, 10, 30, 60, 120, 300},
	}, []string{"agent_type", "status"})

	AgentTasksRunning = promauto.NewGaugeVec(prometheus.GaugeOpts{
		Name: "agent_tasks_running",
		Help: "Currently running agent tasks by type",
	}, []string{"agent_type"})

	// Business metrics — Hallucinations
	HallucinationsDetected = promauto.NewCounter(prometheus.CounterOpts{
		Name: "hallucinations_detected_total",
		Help: "Total hallucinations detected",
	})

	HallucinationsResolved = promauto.NewCounter(prometheus.CounterOpts{
		Name: "hallucinations_resolved_total",
		Help: "Total hallucinations resolved",
	})

	// Business metrics — WebSocket
	WSClientsConnected = promauto.NewGauge(prometheus.GaugeOpts{
		Name: "ws_clients_connected",
		Help: "Number of active WebSocket connections",
	})

	// Business metrics — Worker
	StuckTasksRecovered = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "stuck_tasks_recovered_total",
		Help: "Stuck agent tasks recovered by worker",
	}, []string{"table"})
)

// GinMiddleware instruments every HTTP request with Prometheus metrics.
func GinMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Skip /metrics itself to avoid infinite recursion noise
		if c.Request.URL.Path == "/metrics" {
			c.Next()
			return
		}

		start := time.Now()
		HTTPRequestsInFlight.Inc()

		c.Next()

		HTTPRequestsInFlight.Dec()
		duration := time.Since(start).Seconds()
		status := strconv.Itoa(c.Writer.Status())

		// Use route pattern (e.g. /api/v1/agents/:id) not actual path to avoid cardinality explosion
		route := c.FullPath()
		if route == "" {
			route = "unknown"
		}

		HTTPRequestsTotal.WithLabelValues(c.Request.Method, route, status).Inc()
		HTTPRequestDuration.WithLabelValues(c.Request.Method, route).Observe(duration)
	}
}
