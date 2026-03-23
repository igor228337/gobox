package metrics

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/labstack/echo/v5"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"

	"finalstack/internal/config"
	"finalstack/internal/module"
)

func init() {
	prometheus.MustRegister(RequestsTotal, RequestDuration)
	module.Register("metrics", func() module.Module {
		return &Metrics{}
	})
}

var (
	RequestsTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "Total number of HTTP requests",
		},
		[]string{"method", "path", "status"},
	)
	RequestDuration = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "http_request_duration_seconds",
			Help:    "HTTP request duration in seconds",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"method", "path"},
	)
)

type Metrics struct {
	cfg    *config.Config
	echo   *echo.Echo
	server *http.Server
}

func (m *Metrics) Name() string                 { return "metrics" }
func (m *Metrics) Init(_ context.Context) error { return nil }
func (m *Metrics) SetConfig(cfg *config.Config) { m.cfg = cfg }
func (m *Metrics) SetEcho(e *echo.Echo)         { m.echo = e }

func (m *Metrics) Start(_ context.Context) error {
	port := m.cfg.MetricsPort
	if port == "" {
		port = "2112"
	}

	mux := http.NewServeMux()
	mux.Handle("/metrics", promhttp.Handler())

	m.server = &http.Server{
		Addr:    ":" + port,
		Handler: mux,
	}

	go func() {
		slog.Info("metrics server started", "port", port)
		if err := m.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("metrics serve", "error", err)
		}
	}()

	m.echo.Use(metricsMiddleware())
	return nil
}

func (m *Metrics) Stop(ctx context.Context) error {
	if m.server != nil {
		return m.server.Shutdown(ctx)
	}
	return nil
}

func metricsMiddleware() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			responseWriter := &statusCapturingResponseWriter{ResponseWriter: c.Response(), status: http.StatusOK}
			c.SetResponse(responseWriter)

			timer := prometheus.NewTimer(RequestDuration.WithLabelValues(
				c.Request().Method,
				c.Request().URL.Path,
			))

			err := next(c)
			timer.ObserveDuration()

			RequestsTotal.WithLabelValues(
				c.Request().Method,
				c.Request().URL.Path,
				fmt.Sprintf("%d", responseWriter.status),
			).Inc()

			return err
		}
	}
}

type statusCapturingResponseWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusCapturingResponseWriter) WriteHeader(status int) {
	w.status = status
	w.ResponseWriter.WriteHeader(status)
}
