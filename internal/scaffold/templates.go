package scaffold

var GoboxYML = `name: {{.Name}}

server:
  host: "0.0.0.0"
  port: 8080

modules:
{{- range .Modules}}
  - {{.}}
{{- end}}
`

var EnvExample = `COMPOSE_PROJECT_NAME={{.Name}}

SERVER_HOST=0.0.0.0
SERVER_PORT=8080
GRPC_PORT=9090
METRICS_PORT=2112

POSTGRES_USER=gobox
POSTGRES_PASSWORD=gobox
POSTGRES_DB={{.Name}}
POSTGRES_PORT=5432
DATABASE_URL=postgres://gobox:gobox@localhost:5432/{{.Name}}?sslmode=disable
DATABASE_TLS=false

PGBOUNCER_PORT=6432
PGBOUNCER_MAX_CONN=1000
PGBOUNCER_POOL_SIZE=25

REDIS_PORT=6379
REDIS_URL=localhost:6379
REDIS_PASSWORD=

NATS_PORT=4222
NATS_URL=nats://localhost:4222

KAFKA_PORT=9092
KAFKA_BROKERS=localhost:9092

PROMETHEUS_PORT=9091
GRAFANA_PORT=3000
GRAFANA_USER=admin
GRAFANA_PASSWORD=admin

JWT_PRIVATE_KEY=certs/private.pem
JWT_PUBLIC_KEY=certs/public.pem

SWAGGER_ENABLED=true
`

var Gitignore = `bin/
tmp/
vendor/
.env
certs/*.pem
*.swp
.DS_Store
ent/generate.go
`

var Dockerignore = `bin/
tmp/
.git/
.env
certs/
*.md
`

var Dockerfile = `FROM golang:1.24-alpine AS builder
WORKDIR /app
COPY go.* ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /bin/api ./cmd/api

FROM alpine:3.21
RUN apk --no-cache add ca-certificates
WORKDIR /app
COPY --from=builder /bin/api .
COPY --from=builder /app/gobox.yml .
COPY --from=builder /app/migrations ./migrations
EXPOSE 8080 9090
CMD ["./api"]
`

var MainGo = `package main

import (
"log"

"{{.Module}}/internal/app"
"{{.Module}}/internal/config"
{{range .RuntimeModules}}
_ "{{$.Module}}/internal/modules/{{.}}"
{{- end}}
)

func main() {
cfg, err := config.Load("gobox.yml")
if err != nil {
log.Fatalf("config: %v", err)
}

application := app.New(cfg)
if err := application.Run(); err != nil {
log.Fatalf("app: %v", err)
}
}
`

var AppGo = `package app

import (
"context"
"fmt"
"log/slog"
"os"
"os/signal"
"syscall"
"time"

"github.com/labstack/echo/v5"
"github.com/labstack/echo/v5/middleware"

"{{.Module}}/internal/config"
"{{.Module}}/internal/handler"
"{{.Module}}/internal/module"
)

type App struct {
Config  *config.Config
Echo    *echo.Echo
Logger  *slog.Logger
modules []module.Module
}

func New(cfg *config.Config) *App {
logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
Level: slog.LevelInfo,
}))

e := echo.New()
e.Use(middleware.Recover())
e.Use(middleware.RequestID())

return &App{
Config:  cfg,
Echo:    e,
Logger:  logger,
modules: make([]module.Module, 0),
}
}

func (a *App) Module(name string) module.Module {
for _, m := range a.modules {
if m.Name() == name {
return m
}
}
return nil
}

func (a *App) Run() error {
ctx, cancel := context.WithCancel(context.Background())
defer cancel()

if err := a.loadModules(ctx); err != nil {
return err
}

handler.RegisterHealth(a.Echo, a.modules)

addr := fmt.Sprintf("%s:%d", a.Config.Server.Host, a.Config.Server.Port)

ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
defer stop()

sc := echo.StartConfig{
Address: addr,
}

a.Logger.Info("http server starting", "addr", addr)
err := sc.Start(ctx, a.Echo)

a.Logger.Info("shutting down")
shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
defer shutdownCancel()

for i := len(a.modules) - 1; i >= 0; i-- {
mod := a.modules[i]
a.Logger.Info("stopping module", "name", mod.Name())
if stopErr := mod.Stop(shutdownCtx); stopErr != nil {
a.Logger.Error("module stop failed", "name", mod.Name(), "error", stopErr)
}
}

return err
}

func (a *App) loadModules(ctx context.Context) error {
for _, name := range a.Config.Modules {
factory, ok := module.Get(name)
if !ok {
return fmt.Errorf("unknown module: %s (available: %v)", name, module.Available())
}

mod := factory()

if c, ok := mod.(module.Configurable); ok {
c.SetConfig(a.Config)
}

if ea, ok := mod.(module.EchoAware); ok {
ea.SetEcho(a.Echo)
}

a.Logger.Info("initializing module", "name", name)
if err := mod.Init(ctx); err != nil {
return fmt.Errorf("init module %s: %w", name, err)
}

a.Logger.Info("starting module", "name", name)
if err := mod.Start(ctx); err != nil {
return fmt.Errorf("start module %s: %w", name, err)
}

a.modules = append(a.modules, mod)
}
return nil
}
`

var ConfigGo = `package config

import (
"fmt"
"strings"

"github.com/spf13/viper"
)

type Config struct {
Name    string   ` + "`" + `mapstructure:"name"` + "`" + `
Server  Server   ` + "`" + `mapstructure:"server"` + "`" + `
Modules []string ` + "`" + `mapstructure:"modules"` + "`" + `

DatabaseURL string ` + "`" + `mapstructure:"database_url"` + "`" + `

RedisURL  string ` + "`" + `mapstructure:"redis_url"` + "`" + `
RedisPass string ` + "`" + `mapstructure:"redis_password"` + "`" + `

NatsURL      string ` + "`" + `mapstructure:"nats_url"` + "`" + `
KafkaBrokers string ` + "`" + `mapstructure:"kafka_brokers"` + "`" + `
GRPCPort     string ` + "`" + `mapstructure:"grpc_port"` + "`" + `

JWTPrivateKey string ` + "`" + `mapstructure:"jwt_private_key"` + "`" + `
JWTPublicKey  string ` + "`" + `mapstructure:"jwt_public_key"` + "`" + `

SwaggerEnabled bool ` + "`" + `mapstructure:"swagger_enabled"` + "`" + `
MetricsPort    string ` + "`" + `mapstructure:"metrics_port"` + "`" + `
}

type Server struct {
Host string ` + "`" + `mapstructure:"host"` + "`" + `
Port int    ` + "`" + `mapstructure:"port"` + "`" + `
}

func Load(path string) (*Config, error) {
v := viper.New()

v.SetConfigFile(path)
v.SetConfigType("yaml")

v.SetDefault("server.host", "0.0.0.0")
v.SetDefault("server.port", 8080)
v.SetDefault("grpc_port", "9090")
v.SetDefault("swagger_enabled", true)
v.SetDefault("metrics_port", "2112")

v.AutomaticEnv()
v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

v.BindEnv("server.host", "SERVER_HOST")
v.BindEnv("server.port", "SERVER_PORT")
v.BindEnv("database_url", "DATABASE_URL")
v.BindEnv("redis_url", "REDIS_URL")
v.BindEnv("redis_password", "REDIS_PASSWORD")
v.BindEnv("nats_url", "NATS_URL")
v.BindEnv("kafka_brokers", "KAFKA_BROKERS")
v.BindEnv("grpc_port", "GRPC_PORT")
v.BindEnv("jwt_private_key", "JWT_PRIVATE_KEY")
v.BindEnv("jwt_public_key", "JWT_PUBLIC_KEY")
v.BindEnv("swagger_enabled", "SWAGGER_ENABLED")
v.BindEnv("metrics_port", "METRICS_PORT")

if err := v.ReadInConfig(); err != nil {
return nil, fmt.Errorf("read config: %w", err)
}

cfg := &Config{}
if err := v.Unmarshal(cfg); err != nil {
return nil, fmt.Errorf("unmarshal config: %w", err)
}

return cfg, nil
}
`

var ModuleGo = `package module

import "context"

type Module interface {
Name() string
Init(ctx context.Context) error
Start(ctx context.Context) error
Stop(ctx context.Context) error
}

type HealthChecker interface {
Health(ctx context.Context) error
}
`

var RegistryGo = `package module

import "fmt"

type Factory func() Module

var factories = map[string]Factory{}

func Register(name string, f Factory) {
if _, exists := factories[name]; exists {
panic(fmt.Sprintf("module %q already registered", name))
}
factories[name] = f
}

func Get(name string) (Factory, bool) {
f, ok := factories[name]
return f, ok
}

func Available() []string {
names := make([]string, 0, len(factories))
for name := range factories {
names = append(names, name)
}
return names
}
`

var ConfigurableGo = `package module

import (
"{{.Module}}/internal/config"
"github.com/labstack/echo/v5"
)

type Configurable interface {
SetConfig(cfg *config.Config)
}

type EchoAware interface {
SetEcho(e *echo.Echo)
}
`

var ApperrGo = `package apperr

import (
"errors"
"fmt"
)

var (
ErrNotFound         = errors.New("resource not found")
ErrAlreadyExists    = errors.New("resource already exists")
ErrUnauthorized     = errors.New("unauthorized")
ErrForbidden        = errors.New("forbidden")
ErrValidation       = errors.New("validation failed")
ErrInternal         = errors.New("internal server error")
ErrBadRequest       = errors.New("bad request")
ErrConflict         = errors.New("conflict")
ErrTimeout          = errors.New("request timeout")
ErrServiceDown      = errors.New("service unavailable")
ErrInvalidToken     = errors.New("invalid token")
ErrExpiredToken     = errors.New("token expired")
ErrMissingConfig    = errors.New("missing configuration")
ErrDatabaseConn     = errors.New("database connection failed")
ErrModuleNotFound   = errors.New("module not found")
ErrModuleRegistered = errors.New("module already registered")
)

func Wrap(base error, msg string) error {
return fmt.Errorf("%s: %w", msg, base)
}
`

var HealthGo = `package handler

import (
"context"
"net/http"
"time"

"github.com/labstack/echo/v5"

"{{.Module}}/internal/module"
)

func RegisterHealth(e *echo.Echo, modules []module.Module) {
e.GET("/health", func(c *echo.Context) error {
ctx, cancel := context.WithTimeout(c.Request().Context(), 5*time.Second)
defer cancel()

status := map[string]string{}
healthy := true

for _, mod := range modules {
if hc, ok := mod.(module.HealthChecker); ok {
if err := hc.Health(ctx); err != nil {
status[mod.Name()] = err.Error()
healthy = false
} else {
status[mod.Name()] = "ok"
}
}
}

result := map[string]any{
"status":  "ok",
"modules": status,
}

if !healthy {
result["status"] = "degraded"
return c.JSON(http.StatusServiceUnavailable, result)
}

return c.JSON(http.StatusOK, result)
})
}
`

var DomainUserGo = `package domain

import "time"

type User struct {
ID        string    ` + "`" + `json:"id"` + "`" + `
Email     string    ` + "`" + `json:"email"` + "`" + `
CreatedAt time.Time ` + "`" + `json:"created_at"` + "`" + `
UpdatedAt time.Time ` + "`" + `json:"updated_at"` + "`" + `
}
`

var TaskfileYML = `version: '3'

tasks:
  setup:
    desc: Create .env and JWT keys for the project
    cmds:
      - gobox setup

  dev:
    desc: Start the API server
    cmds:
      - go run ./cmd/api

  build:
    desc: Build API binary
    cmds:
      - go build -o bin/api ./cmd/api

  infra:
    desc: Start infrastructure for enabled modules
    cmds:
      - docker compose up -d

  compose-up:
    desc: Start full project in Docker Compose
    cmds:
      - docker compose up --build -d

  compose-down:
    desc: Stop full project in Docker Compose
    cmds:
      - docker compose down

  compose-logs:
    desc: Follow Docker Compose logs
    cmds:
      - docker compose logs -f

  infra-down:
    desc: Stop infrastructure
    cmds:
      - docker compose down

  migrate-up:
    desc: Run pending migrations
    dotenv: ['.env']
    cmds:
      - migrate -path migrations -database "$DATABASE_URL" up

  migrate-down:
    desc: Rollback last migration
    dotenv: ['.env']
    cmds:
      - migrate -path migrations -database "$DATABASE_URL" down 1

  migrate-create:
    desc: Create migration
    cmds:
      - migrate create -ext sql -dir migrations -seq ` + "{{ \"{{.CLI_ARGS}}\" }}" + `

  swagger:
    desc: Generate swagger docs
    cmds:
      - swag init -g cmd/api/main.go -o docs

  test:
    desc: Run tests
    cmds:
      - go test ./...

  lint:
    desc: Run linter
    cmds:
      - golangci-lint run
`

var PgBouncerINI = `[databases]
{{.Name}} = host=${DB_HOST} port=5432 dbname={{.Name}}

[pgbouncer]
listen_addr = 0.0.0.0
listen_port = 6432
auth_type = md5
auth_file = /etc/pgbouncer/userlist.txt
pool_mode = transaction
max_client_conn = 1000
default_pool_size = 25
`

var PgBouncerUserlist = `"gobox" "gobox"
`
