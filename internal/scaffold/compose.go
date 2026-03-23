package scaffold

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func GenerateCompose(projectDir string, modules []string) error {
	has := func(name string) bool {
		for _, m := range modules {
			if m == name {
				return true
			}
		}
		return false
	}

	var sb strings.Builder
	sb.WriteString("services:\n")

	if has("database") {
		sb.WriteString(`
  postgres:
    image: postgres:16-alpine
    environment:
      POSTGRES_USER: ${POSTGRES_USER:-gobox}
      POSTGRES_PASSWORD: ${POSTGRES_PASSWORD:-gobox}
      POSTGRES_DB: ${POSTGRES_DB:-gobox}
    ports:
      - "${POSTGRES_PORT:-5432}:5432"
    volumes:
      - pgdata:/var/lib/postgresql/data
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U ${POSTGRES_USER:-gobox}"]
      interval: 5s
      timeout: 5s
      retries: 5
`)
	}

	if has("pgbouncer") {
		sb.WriteString(`
  pgbouncer:
    image: edoburu/pgbouncer:latest
    environment:
      DATABASE_URL: postgres://${POSTGRES_USER:-gobox}:${POSTGRES_PASSWORD:-gobox}@postgres:5432/${POSTGRES_DB:-gobox}
      MAX_CLIENT_CONN: ${PGBOUNCER_MAX_CONN:-1000}
      DEFAULT_POOL_SIZE: ${PGBOUNCER_POOL_SIZE:-25}
      POOL_MODE: transaction
    ports:
      - "${PGBOUNCER_PORT:-6432}:6432"
    depends_on:
      postgres:
        condition: service_healthy
`)
	}

	if has("redis") {
		sb.WriteString(`
  redis:
    image: redis:7-alpine
    command: redis-server --requirepass ${REDIS_PASSWORD:-}
    ports:
      - "${REDIS_PORT:-6379}:6379"
    healthcheck:
      test: ["CMD", "redis-cli", "-a", "${REDIS_PASSWORD:-}", "ping"]
      interval: 5s
      timeout: 5s
      retries: 5
`)
	}

	if has("nats") {
		sb.WriteString(`
  nats:
    image: nats:2-alpine
    ports:
      - "${NATS_PORT:-4222}:4222"
      - "8222:8222"
    command: ["--http_port", "8222"]
    healthcheck:
      test: ["CMD", "wget", "--spider", "-q", "http://localhost:8222/healthz"]
      interval: 5s
      timeout: 5s
      retries: 5
`)
	}

	if has("kafka") {
		sb.WriteString(`
  kafka:
    image: bitnami/kafka:latest
    environment:
      KAFKA_CFG_NODE_ID: 0
      KAFKA_CFG_PROCESS_ROLES: controller,broker
      KAFKA_CFG_CONTROLLER_QUORUM_VOTERS: 0@kafka:9093
      KAFKA_CFG_LISTENERS: PLAINTEXT://:9092,CONTROLLER://:9093
      KAFKA_CFG_ADVERTISED_LISTENERS: PLAINTEXT://localhost:9092
      KAFKA_CFG_CONTROLLER_LISTENER_NAMES: CONTROLLER
      KAFKA_CFG_LISTENER_SECURITY_PROTOCOL_MAP: CONTROLLER:PLAINTEXT,PLAINTEXT:PLAINTEXT
    ports:
      - "${KAFKA_PORT:-9092}:9092"
`)
	}

	if has("database") || has("pgbouncer") {
		sb.WriteString("\nvolumes:\n  pgdata:\n")
	}

	composePath := filepath.Join(projectDir, "docker-compose.yml")
	if err := os.WriteFile(composePath, []byte(sb.String()), 0o644); err != nil {
		return fmt.Errorf("write docker-compose.yml: %w", err)
	}
	return nil
}
