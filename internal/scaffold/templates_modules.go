package scaffold

var DatabaseModuleGo = `package database

import (
"context"
"database/sql"
"fmt"

_ "github.com/jackc/pgx/v5/stdlib"

"{{.Module}}/internal/config"
"{{.Module}}/internal/module"
)

func init() {
module.Register("database", func() module.Module {
return &Database{}
})
}

type Database struct {
cfg *config.Config
db  *sql.DB
}

func (d *Database) Name() string         { return "database" }
func (d *Database) Init(_ context.Context) error { return nil }
func (d *Database) SetConfig(cfg *config.Config) { d.cfg = cfg }

func (d *Database) Start(ctx context.Context) error {
dsn := d.cfg.DatabaseURL
if dsn == "" {
return fmt.Errorf("DATABASE_URL is required")
}
db, err := sql.Open("pgx", dsn)
if err != nil {
return fmt.Errorf("open database: %w", err)
}
db.SetMaxOpenConns(25)
db.SetMaxIdleConns(5)
d.db = db
return d.db.PingContext(ctx)
}

func (d *Database) Stop(_ context.Context) error {
if d.db != nil {
return d.db.Close()
}
return nil
}

func (d *Database) Health(ctx context.Context) error {
return d.db.PingContext(ctx)
}

func (d *Database) DB() *sql.DB {
return d.db
}
`

var RedisModuleGo = `package redis

import (
"context"
"crypto/tls"

goredis "github.com/redis/go-redis/v9"

"{{.Module}}/internal/config"
"{{.Module}}/internal/module"
)

func init() {
module.Register("redis", func() module.Module {
return &Redis{}
})
}

type Redis struct {
cfg    *config.Config
client *goredis.Client
}

func (r *Redis) Name() string                     { return "redis" }
func (r *Redis) Init(_ context.Context) error      { return nil }
func (r *Redis) SetConfig(cfg *config.Config)      { r.cfg = cfg }

func (r *Redis) Start(ctx context.Context) error {
addr := r.cfg.RedisURL
if addr == "" {
addr = "localhost:6379"
}
opts := &goredis.Options{
Addr:     addr,
Password: r.cfg.RedisPass,
}
if r.cfg.RedisPass != "" {
opts.TLSConfig = &tls.Config{MinVersion: tls.VersionTLS12}
}
r.client = goredis.NewClient(opts)
return r.client.Ping(ctx).Err()
}

func (r *Redis) Stop(_ context.Context) error {
if r.client != nil {
return r.client.Close()
}
return nil
}

func (r *Redis) Health(ctx context.Context) error {
return r.client.Ping(ctx).Err()
}

func (r *Redis) Client() *goredis.Client {
return r.client
}
`

var NatsModuleGo = `package nats

import (
"context"
"fmt"

natsgo "github.com/nats-io/nats.go"

"{{.Module}}/internal/config"
"{{.Module}}/internal/module"
)

func init() {
module.Register("nats", func() module.Module {
return &NATS{}
})
}

type NATS struct {
cfg  *config.Config
conn *natsgo.Conn
}

func (n *NATS) Name() string                     { return "nats" }
func (n *NATS) Init(_ context.Context) error      { return nil }
func (n *NATS) SetConfig(cfg *config.Config)      { n.cfg = cfg }

func (n *NATS) Start(_ context.Context) error {
url := n.cfg.NatsURL
if url == "" {
url = natsgo.DefaultURL
}
conn, err := natsgo.Connect(url)
if err != nil {
return fmt.Errorf("connect nats: %w", err)
}
n.conn = conn
return nil
}

func (n *NATS) Stop(_ context.Context) error {
if n.conn != nil {
n.conn.Close()
}
return nil
}

func (n *NATS) Health(_ context.Context) error {
if n.conn == nil || !n.conn.IsConnected() {
return fmt.Errorf("nats not connected")
}
return nil
}

func (n *NATS) Conn() *natsgo.Conn {
return n.conn
}
`

var KafkaModuleGo = `package kafka

import (
"context"
"fmt"
"strings"

kafkago "github.com/segmentio/kafka-go"

"{{.Module}}/internal/config"
"{{.Module}}/internal/module"
)

func init() {
module.Register("kafka", func() module.Module {
return &Kafka{}
})
}

type Kafka struct {
cfg     *config.Config
brokers []string
}

func (k *Kafka) Name() string                     { return "kafka" }
func (k *Kafka) Init(_ context.Context) error      { return nil }
func (k *Kafka) SetConfig(cfg *config.Config)      { k.cfg = cfg }

func (k *Kafka) Start(ctx context.Context) error {
b := k.cfg.KafkaBrokers
if b == "" {
b = "localhost:9092"
}
k.brokers = strings.Split(b, ",")
conn, err := kafkago.DialContext(ctx, "tcp", k.brokers[0])
if err != nil {
return fmt.Errorf("kafka dial: %w", err)
}
return conn.Close()
}

func (k *Kafka) Stop(_ context.Context) error { return nil }

func (k *Kafka) Health(ctx context.Context) error {
conn, err := kafkago.DialContext(ctx, "tcp", k.brokers[0])
if err != nil {
return err
}
return conn.Close()
}

func (k *Kafka) NewWriter(topic string) *kafkago.Writer {
return &kafkago.Writer{
Addr:     kafkago.TCP(k.brokers...),
Topic:    topic,
Balancer: &kafkago.LeastBytes{},
}
}

func (k *Kafka) NewReader(topic, groupID string) *kafkago.Reader {
return kafkago.NewReader(kafkago.ReaderConfig{
Brokers: k.brokers,
Topic:   topic,
GroupID: groupID,
})
}
`

var GrpcModuleGo = `package grpc

import (
"context"
"fmt"
"log/slog"
"net"

"google.golang.org/grpc"
"google.golang.org/grpc/health"
healthpb "google.golang.org/grpc/health/grpc_health_v1"

"{{.Module}}/internal/config"
"{{.Module}}/internal/module"
)

func init() {
module.Register("grpc", func() module.Module {
return &GRPC{}
})
}

type GRPC struct {
cfg      *config.Config
server   *grpc.Server
listener net.Listener
}

func (g *GRPC) Name() string                     { return "grpc" }
func (g *GRPC) Init(_ context.Context) error      { return nil }
func (g *GRPC) SetConfig(cfg *config.Config)      { g.cfg = cfg }

func (g *GRPC) Start(_ context.Context) error {
port := g.cfg.GRPCPort
if port == "" {
port = "9090"
}
g.server = grpc.NewServer()
healthpb.RegisterHealthServer(g.server, health.NewServer())

lis, err := net.Listen("tcp", ":"+port)
if err != nil {
return fmt.Errorf("grpc listen :%s: %w", port, err)
}
g.listener = lis
go func() {
slog.Info("grpc server started", "port", port)
if err := g.server.Serve(lis); err != nil {
slog.Error("grpc serve", "error", err)
}
}()
return nil
}

func (g *GRPC) Stop(_ context.Context) error {
if g.server != nil {
g.server.GracefulStop()
}
return nil
}

func (g *GRPC) Server() *grpc.Server {
return g.server
}
`

var MetricsModuleGo = `package metrics

import (
"context"
"fmt"
"log/slog"
"net/http"

"github.com/labstack/echo/v5"
"github.com/prometheus/client_golang/prometheus"
"github.com/prometheus/client_golang/prometheus/promhttp"

"{{.Module}}/internal/config"
"{{.Module}}/internal/module"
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

func (m *Metrics) Name() string                     { return "metrics" }
func (m *Metrics) Init(_ context.Context) error      { return nil }
func (m *Metrics) SetConfig(cfg *config.Config)      { m.cfg = cfg }
func (m *Metrics) SetEcho(e *echo.Echo)              { m.echo = e }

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
`

var SwaggerModuleGo = `package swagger

import (
"context"
"log/slog"

"github.com/labstack/echo/v5"

"{{.Module}}/internal/config"
"{{.Module}}/internal/module"
)

func init() {
module.Register("swagger", func() module.Module {
return &Swagger{}
})
}

type Swagger struct {
cfg  *config.Config
echo *echo.Echo
}

func (s *Swagger) Name() string                     { return "swagger" }
func (s *Swagger) Init(_ context.Context) error      { return nil }
func (s *Swagger) SetConfig(cfg *config.Config)      { s.cfg = cfg }
func (s *Swagger) SetEcho(e *echo.Echo)              { s.echo = e }

func (s *Swagger) Start(_ context.Context) error {
if !s.cfg.SwaggerEnabled {
slog.Info("swagger disabled")
return nil
}
s.echo.Static("/docs", "docs")
slog.Info("swagger docs available at /docs")
return nil
}

func (s *Swagger) Stop(_ context.Context) error { return nil }
`
