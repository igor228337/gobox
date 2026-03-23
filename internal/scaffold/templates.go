package scaffold

var GoboxYML = `name: {{.Name}}

server:
  host: "0.0.0.0"
  port: 8080

modules:
  - database
`

var EnvExample = `SERVER_PORT=8080

DATABASE_URL=postgres://gobox:gobox@localhost:5432/{{.Name}}?sslmode=disable
DATABASE_TLS=false

PGBOUNCER_ENABLED=false
PGBOUNCER_PORT=6432

REDIS_URL=localhost:6379
REDIS_PASSWORD=
REDIS_TLS=false

NATS_URL=nats://localhost:4222

KAFKA_BROKERS=localhost:9092

GRPC_PORT=9090

JWT_PRIVATE_KEY=certs/private.pem
JWT_PUBLIC_KEY=certs/public.pem

SWAGGER_ENABLED=true
`

var Gitignore = `bin/
tmp/
vendor/
.env
certs/
*.swp
.DS_Store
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

_ "{{.Module}}/internal/modules/database"
_ "{{.Module}}/internal/modules/grpc"
_ "{{.Module}}/internal/modules/kafka"
_ "{{.Module}}/internal/modules/nats"
_ "{{.Module}}/internal/modules/redis"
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

var DomainUserGo = `package domain

import "time"

type User struct {
ID        string
Email     string
Password  string
CreatedAt time.Time
UpdatedAt time.Time
}
`

var DomainUserRepoGo = `package domain

import "context"

type UserRepository interface {
Create(ctx context.Context, user *User) error
GetByID(ctx context.Context, id string) (*User, error)
GetByEmail(ctx context.Context, email string) (*User, error)
}
`

var UsecaseUserGo = `package usecase

import (
"context"

"{{.Module}}/internal/domain"
)

type UserUseCase struct {
repo domain.UserRepository
}

func NewUserUseCase(repo domain.UserRepository) *UserUseCase {
return &UserUseCase{repo: repo}
}

func (uc *UserUseCase) GetByID(ctx context.Context, id string) (*domain.User, error) {
return uc.repo.GetByID(ctx, id)
}
`

var TaskfileYML = `version: '3'

tasks:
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
      - migrate create -ext sql -dir migrations -seq {{ "{{.CLI_ARGS}}" }}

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

var MigrationInit = `CREATE TABLE IF NOT EXISTS schema_migrations (
    version BIGINT PRIMARY KEY,
    dirty BOOLEAN NOT NULL DEFAULT FALSE
);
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
