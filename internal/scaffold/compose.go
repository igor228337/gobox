package scaffold

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

func GenerateCompose(projectDir string, modules []string) error {
	has := func(name string) bool {
		for _, moduleName := range modules {
			if moduleName == name {
				return true
			}
		}
		return false
	}

	serviceDirs, _ := discoverServiceDirs(projectDir)
	isMicroWorkspace := len(serviceDirs) > 0

	var sb strings.Builder
	sb.WriteString("services:\n")

	if isMicroWorkspace {
		for index, serviceDir := range serviceDirs {
			serviceName := filepath.Base(serviceDir)
			envPrefix := composeEnvPrefix(serviceName)
			defaultHTTPPort := 8081 + index
			defaultGRPCPort := 9081 + index
			defaultMetricsPort := 2112 + index

			sb.WriteString(fmt.Sprintf(`
  %s:
    build:
      context: ./%s
      dockerfile: docker/Dockerfile
    env_file:
      - .env
    environment:
      SERVER_HOST: 0.0.0.0
      SERVER_PORT: "8080"
      GRPC_PORT: "%d"
      METRICS_PORT: "%d"
    ports:
      - "${%s_PORT:-%d}:8080"
      - "${%s_GRPC_PORT:-%d}:%d"
      - "${%s_METRICS_PORT:-%d}:%d"
`, serviceName, filepath.ToSlash(serviceDir), defaultGRPCPort, defaultMetricsPort, envPrefix, defaultHTTPPort, envPrefix, defaultGRPCPort, defaultGRPCPort, envPrefix, defaultMetricsPort, defaultMetricsPort))

			if dependsOn := composeDependsOn(modules); dependsOn != "" {
				sb.WriteString(dependsOn)
			}
		}
	} else {
		sb.WriteString(`
  api:
    build:
      context: .
      dockerfile: docker/Dockerfile
    env_file:
      - .env
    environment:
      SERVER_HOST: 0.0.0.0
      SERVER_PORT: "8080"
`)
		if has("grpc") {
			sb.WriteString("      GRPC_PORT: \"${GRPC_PORT:-9090}\"\n")
		}
		if has("metrics") {
			sb.WriteString("      METRICS_PORT: \"${METRICS_PORT:-2112}\"\n")
		}
		sb.WriteString("    ports:\n      - \"${SERVER_PORT:-8080}:8080\"\n")
		if has("grpc") {
			sb.WriteString("      - \"${GRPC_PORT:-9090}:${GRPC_PORT:-9090}\"\n")
		}
		if has("metrics") {
			sb.WriteString("      - \"${METRICS_PORT:-2112}:${METRICS_PORT:-2112}\"\n")
		}
		if dependsOn := composeDependsOn(modules); dependsOn != "" {
			sb.WriteString(dependsOn)
		}
	}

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
    ports:
      - "${PGBOUNCER_PORT:-6432}:6432"
    environment:
      DB_HOST: postgres
      DB_PORT: 5432
      DB_USER: ${POSTGRES_USER:-gobox}
      DB_PASSWORD: ${POSTGRES_PASSWORD:-gobox}
      DB_NAME: ${POSTGRES_DB:-gobox}
    volumes:
      - ./docker/pgbouncer/pgbouncer.ini:/etc/pgbouncer/pgbouncer.ini:ro
      - ./docker/pgbouncer/userlist.txt:/etc/pgbouncer/userlist.txt:ro
    command: ["/bin/sh", "-c", "pgbouncer /etc/pgbouncer/pgbouncer.ini"]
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
      KAFKA_CFG_ADVERTISED_LISTENERS: PLAINTEXT://kafka:9092
      KAFKA_CFG_CONTROLLER_LISTENER_NAMES: CONTROLLER
      KAFKA_CFG_LISTENER_SECURITY_PROTOCOL_MAP: CONTROLLER:PLAINTEXT,PLAINTEXT:PLAINTEXT
    ports:
      - "${KAFKA_PORT:-9092}:9092"
`)
	}

	if has("metrics") {
		sb.WriteString(`
  prometheus:
    image: prom/prometheus:latest
    volumes:
      - ./docker/prometheus/prometheus.yml:/etc/prometheus/prometheus.yml:ro
      - prometheus_data:/prometheus
    ports:
      - "${PROMETHEUS_PORT:-9091}:9090"
    command:
      - "--config.file=/etc/prometheus/prometheus.yml"
      - "--storage.tsdb.path=/prometheus"

  grafana:
    image: grafana/grafana:latest
    environment:
      GF_SECURITY_ADMIN_USER: ${GRAFANA_USER:-admin}
      GF_SECURITY_ADMIN_PASSWORD: ${GRAFANA_PASSWORD:-admin}
    volumes:
      - grafana_data:/var/lib/grafana
    ports:
      - "${GRAFANA_PORT:-3000}:3000"
    depends_on:
      - prometheus
`)
	}

	var volumeLines []string
	if has("database") || has("pgbouncer") {
		volumeLines = append(volumeLines, "  pgdata:")
	}
	if has("metrics") {
		volumeLines = append(volumeLines, "  prometheus_data:", "  grafana_data:")
	}
	if len(volumeLines) > 0 {
		sb.WriteString("\nvolumes:\n")
		for _, volumeLine := range volumeLines {
			sb.WriteString(volumeLine + "\n")
		}
	}

	composePath := filepath.Join(projectDir, "docker-compose.yml")
	if err := os.WriteFile(composePath, []byte(sb.String()), 0o644); err != nil {
		return fmt.Errorf("write docker-compose.yml: %w", err)
	}

	if has("metrics") {
		if err := writePrometheusConfig(projectDir, serviceDirs, isMicroWorkspace); err != nil {
			return err
		}
	}

	return nil
}

func composeDependsOn(modules []string) string {
	var services []string
	for _, moduleName := range modules {
		switch moduleName {
		case "database":
			services = append(services, "postgres")
		case "pgbouncer":
			services = append(services, "pgbouncer")
		case "redis", "nats", "kafka":
			services = append(services, moduleName)
		}
	}
	if len(services) == 0 {
		return ""
	}

	sort.Strings(services)
	services = compactStrings(services)

	var sb strings.Builder
	sb.WriteString("    depends_on:\n")
	for _, serviceName := range services {
		condition := "service_started"
		if serviceName == "postgres" {
			condition = "service_healthy"
		}
		sb.WriteString(fmt.Sprintf("      %s:\n        condition: %s\n", serviceName, condition))
	}

	return sb.String()
}

func discoverServiceDirs(projectDir string) ([]string, error) {
	servicesDir := filepath.Join(projectDir, "services")
	entries, err := os.ReadDir(servicesDir)
	if err != nil {
		return nil, err
	}

	serviceDirs := make([]string, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() {
			serviceDirs = append(serviceDirs, filepath.Join("services", entry.Name()))
		}
	}
	sort.Strings(serviceDirs)
	return serviceDirs, nil
}

func writePrometheusConfig(projectDir string, serviceDirs []string, isMicroWorkspace bool) error {
	promDir := filepath.Join(projectDir, "docker", "prometheus")
	if err := os.MkdirAll(promDir, 0o755); err != nil {
		return err
	}

	var sb strings.Builder
	sb.WriteString("global:\n  scrape_interval: 15s\n\nscrape_configs:\n")
	if isMicroWorkspace {
		for index, serviceDir := range serviceDirs {
			serviceName := filepath.Base(serviceDir)
			metricsPort := 2112 + index
			sb.WriteString(fmt.Sprintf("  - job_name: %s\n    static_configs:\n      - targets: [\"%s:%d\"]\n", serviceName, serviceName, metricsPort))
		}
	} else {
		sb.WriteString("  - job_name: api\n    static_configs:\n      - targets: [\"api:2112\"]\n")
	}

	promPath := filepath.Join(promDir, "prometheus.yml")
	if err := os.WriteFile(promPath, []byte(sb.String()), 0o644); err != nil {
		return fmt.Errorf("write prometheus.yml: %w", err)
	}
	return nil
}

func compactStrings(values []string) []string {
	if len(values) == 0 {
		return nil
	}

	result := values[:1]
	for _, value := range values[1:] {
		if value != result[len(result)-1] {
			result = append(result, value)
		}
	}
	return result
}

func composeEnvPrefix(name string) string {
	name = strings.ToUpper(name)
	name = strings.ReplaceAll(name, "-", "_")
	return name
}
