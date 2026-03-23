package scaffold

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

var MicroWorkspaceGoboxYML = `name: {{.Name}}
type: micro

modules:
{{- range .Modules}}
  - {{.}}
{{- end}}
`

var MicroWorkspaceTaskfileYML = `version: '3'

tasks:
	infra:
		desc: Start workspace through Docker Compose without rebuilding images
		cmds:
			- docker compose up -d

	infra-down:
		desc: Stop workspace containers without removing them
		cmds:
			- docker compose stop

	compose-up:
		desc: Start full microservice workspace in Docker Compose
		cmds:
			- docker compose up --build -d

	compose-down:
		desc: Stop full microservice workspace
		cmds:
			- docker compose down

	compose-logs:
		desc: Follow Docker Compose logs
		cmds:
			- docker compose logs -f

	test:
		desc: Run tests for all services
		cmds:
			- go test ./...

	lint:
		desc: Run linter for all services
		cmds:
			- golangci-lint run ./...
`

var ServiceGoboxYML = `name: {{.Name}}

server:
  host: "0.0.0.0"
  port: 8080

modules:
{{- range .Modules}}
  - {{.}}
{{- end}}
`

func CreateMicroWorkspace(name string, defaultModules []string) error {
	dirs := []string{
		"services",
		"pkg/shared",
		"docker/pgbouncer",
	}

	for _, dir := range dirs {
		if err := os.MkdirAll(filepath.Join(name, dir), 0o755); err != nil {
			return fmt.Errorf("create dir %s: %w", dir, err)
		}
	}

	data := ProjectData{
		Name:    name,
		Module:  name,
		Modules: defaultModules,
	}

	files := map[string]string{
		"gobox.yml":     MicroWorkspaceGoboxYML,
		".env.example":  EnvExample,
		".gitignore":    Gitignore,
		".dockerignore": Dockerignore,
		"Taskfile.yml":  MicroWorkspaceTaskfileYML,
	}

	for path, tmplStr := range files {
		content, err := render(tmplStr, data)
		if err != nil {
			return fmt.Errorf("render %s: %w", path, err)
		}
		fullPath := filepath.Join(name, path)
		if err := writeGeneratedFile(fullPath, []byte(content)); err != nil {
			return fmt.Errorf("write %s: %w", path, err)
		}
	}

	if err := GenerateCompose(name, defaultModules); err != nil {
		return err
	}

	if err := RunGoModInit(name, name); err != nil {
		return err
	}

	sharedGo := `package shared

// Shared types and utilities for microservices.
// Put common proto definitions, DTOs, and helpers here.
`
	if err := writeGeneratedFile(filepath.Join(name, "pkg/shared/shared.go"), []byte(sharedGo)); err != nil {
		return err
	}

	return nil
}

func CreateService(svcDir, name, modulePath string, modules []string) error {
	data := ProjectData{
		Name:    name,
		Module:  modulePath,
		Modules: modules,
	}

	dirs := []string{
		"cmd/api",
		"internal/app",
		"internal/config",
		"internal/domain",
		"internal/usecase",
		"internal/handler",
		"internal/repository",
		"internal/middleware",
		"internal/module",
		"internal/apperr",
		"migrations",
	}

	for _, m := range modules {
		dirs = append(dirs, "internal/modules/"+m)
	}

	for _, dir := range dirs {
		if err := os.MkdirAll(filepath.Join(svcDir, dir), 0o755); err != nil {
			return fmt.Errorf("create dir %s: %w", dir, err)
		}
	}

	files := map[string]string{
		"cmd/api/main.go":                 MainGo,
		"docker/Dockerfile":               Dockerfile,
		"internal/app/app.go":             AppGo,
		"internal/config/config.go":       ConfigGo,
		"internal/module/module.go":       ModuleGo,
		"internal/module/registry.go":     RegistryGo,
		"internal/module/configurable.go": ConfigurableGo,
		"internal/apperr/errors.go":       ApperrGo,
		"internal/handler/health.go":      HealthGo,
		"gobox.yml":                       ServiceGoboxYML,
		"Taskfile.yml":                    TaskfileYML,
	}

	moduleFiles := map[string]map[string]string{
		"database": {"internal/modules/database/database.go": DatabaseModuleGo},
		"redis":    {"internal/modules/redis/redis.go": RedisModuleGo},
		"nats":     {"internal/modules/nats/nats.go": NatsModuleGo},
		"kafka":    {"internal/modules/kafka/kafka.go": KafkaModuleGo},
		"grpc":     {"internal/modules/grpc/grpc.go": GrpcModuleGo},
		"metrics":  {"internal/modules/metrics/metrics.go": MetricsModuleGo},
		"swagger":  {"internal/modules/swagger/swagger.go": SwaggerModuleGo},
		"auth":     {"internal/modules/auth/auth.go": AuthModuleGo},
	}

	for _, m := range modules {
		if mf, ok := moduleFiles[m]; ok {
			for path, tmpl := range mf {
				files[path] = tmpl
			}
		}
	}

	for path, tmplStr := range files {
		content, err := render(tmplStr, data)
		if err != nil {
			return fmt.Errorf("render %s: %w", path, err)
		}
		fullPath := filepath.Join(svcDir, path)
		if err := writeGeneratedFile(fullPath, []byte(content)); err != nil {
			return fmt.Errorf("write %s: %w", path, err)
		}
	}

	for _, m := range modules {
		if m == "auth" {
			if err := ScaffoldAuth(svcDir, m); err != nil {
				return fmt.Errorf("scaffold auth: %w", err)
			}
		}
	}

	if err := os.WriteFile(filepath.Join(svcDir, "migrations/.gitkeep"), []byte(""), 0o644); err != nil {
		return err
	}

	if err := appendServiceEnvDefaults(filepath.Dir(filepath.Dir(svcDir)), name); err != nil {
		return err
	}

	return nil
}

func appendServiceEnvDefaults(workspaceDir, serviceName string) error {
	envPath := filepath.Join(workspaceDir, ".env.example")
	existing, err := os.ReadFile(envPath)
	if err != nil {
		return err
	}

	prefix := strings.ToUpper(strings.ReplaceAll(serviceName, "-", "_"))
	block := fmt.Sprintf("\n%s_PORT=8080\n%s_GRPC_PORT=9090\n%s_METRICS_PORT=2112\n", prefix, prefix, prefix)
	if strings.Contains(string(existing), prefix+"_PORT=") {
		return nil
	}

	return os.WriteFile(envPath, append(existing, []byte(block)...), 0o644)
}
