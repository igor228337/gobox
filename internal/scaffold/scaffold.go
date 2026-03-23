package scaffold

import (
	"bytes"
	"fmt"
	"go/format"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"text/template"
)

type ProjectData struct {
	Name    string
	Module  string
	Modules []string
}

var runtimeModules = map[string]struct{}{
	"auth":     {},
	"database": {},
	"grpc":     {},
	"kafka":    {},
	"metrics":  {},
	"nats":     {},
	"redis":    {},
	"swagger":  {},
}

func (p ProjectData) HasModule(name string) bool {
	for _, m := range p.Modules {
		if m == name {
			return true
		}
	}
	return false
}

func (p ProjectData) RuntimeModules() []string {
	modules := make([]string, 0, len(p.Modules))
	for _, moduleName := range p.Modules {
		if _, ok := runtimeModules[moduleName]; ok {
			modules = append(modules, moduleName)
		}
	}
	return modules
}

func CreateProject(name string, modules []string) error {
	data := ProjectData{
		Name:    name,
		Module:  name,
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
		"docker/pgbouncer",
		"docs",
		"certs",
	}

	for _, m := range modules {
		dirs = append(dirs, "internal/modules/"+m)
	}

	for _, dir := range dirs {
		if err := os.MkdirAll(filepath.Join(name, dir), 0o755); err != nil {
			return fmt.Errorf("create dir %s: %w", dir, err)
		}
	}

	files := map[string]string{
		"gobox.yml":                       GoboxYML,
		".env.example":                    EnvExample,
		".gitignore":                      Gitignore,
		".dockerignore":                   Dockerignore,
		"docker/Dockerfile":               Dockerfile,
		"cmd/api/main.go":                 MainGo,
		"internal/app/app.go":             AppGo,
		"internal/config/config.go":       ConfigGo,
		"internal/module/module.go":       ModuleGo,
		"internal/module/registry.go":     RegistryGo,
		"internal/module/configurable.go": ConfigurableGo,
		"internal/apperr/errors.go":       ApperrGo,
		"internal/handler/health.go":      HealthGo,
		"internal/domain/user.go":         DomainUserGo,
		"Taskfile.yml":                    TaskfileYML,
		"docker/pgbouncer/pgbouncer.ini":  PgBouncerINI,
		"docker/pgbouncer/userlist.txt":   PgBouncerUserlist,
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
		fullPath := filepath.Join(name, path)
		if err := writeGeneratedFile(fullPath, []byte(content)); err != nil {
			return fmt.Errorf("write %s: %w", path, err)
		}
	}

	gitkeeps := []string{
		"migrations/.gitkeep",
		"docs/.gitkeep",
		"certs/.gitkeep",
	}
	for _, gk := range gitkeeps {
		if err := os.WriteFile(filepath.Join(name, gk), []byte(""), 0o644); err != nil {
			return fmt.Errorf("write %s: %w", gk, err)
		}
	}

	for _, m := range modules {
		if m == "auth" {
			if err := ScaffoldAuth(name, m); err != nil {
				return fmt.Errorf("scaffold auth: %w", err)
			}
		}
	}

	return nil
}

func RunGoModInit(projectDir, moduleName string) error {
	goMod := exec.Command("go", "mod", "init", moduleName)
	goMod.Dir = projectDir
	goMod.Stdout = os.Stdout
	goMod.Stderr = os.Stderr
	if err := goMod.Run(); err != nil {
		return fmt.Errorf("go mod init: %w", err)
	}

	goTidy := exec.Command("go", "mod", "tidy")
	goTidy.Dir = projectDir
	goTidy.Stdout = os.Stdout
	goTidy.Stderr = os.Stderr
	if err := goTidy.Run(); err != nil {
		return fmt.Errorf("go mod tidy: %w", err)
	}

	if _, err := os.Stat(filepath.Join(projectDir, "ent", "generate.go")); err == nil {
		goGenerate := exec.Command("go", "generate", "./ent")
		goGenerate.Dir = projectDir
		goGenerate.Stdout = os.Stdout
		goGenerate.Stderr = os.Stderr
		if err := goGenerate.Run(); err != nil {
			return fmt.Errorf("go generate ./ent: %w", err)
		}

		goTidy = exec.Command("go", "mod", "tidy")
		goTidy.Dir = projectDir
		goTidy.Stdout = os.Stdout
		goTidy.Stderr = os.Stderr
		if err := goTidy.Run(); err != nil {
			return fmt.Errorf("go mod tidy after ent generate: %w", err)
		}
	}

	return nil
}

func ScaffoldModule(projectDir, moduleName, projectModule string) error {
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

	mf, ok := moduleFiles[moduleName]
	if !ok {
		return nil
	}

	data := ProjectData{
		Name:   filepath.Base(projectDir),
		Module: projectModule,
	}

	for path, tmplStr := range mf {
		content, err := render(tmplStr, data)
		if err != nil {
			return fmt.Errorf("render %s: %w", path, err)
		}
		fullPath := filepath.Join(projectDir, path)
		if err := writeGeneratedFile(fullPath, []byte(content)); err != nil {
			return fmt.Errorf("write %s: %w", path, err)
		}
	}

	return nil
}

func UpdateMainGoImports(projectDir string, modules []string) error {
	moduleName := resolveModuleName(projectDir)

	data := ProjectData{
		Name:    filepath.Base(projectDir),
		Module:  moduleName,
		Modules: modules,
	}

	content, err := render(MainGo, data)
	if err != nil {
		return fmt.Errorf("render main.go: %w", err)
	}

	mainPath := filepath.Join(projectDir, "cmd", "api", "main.go")
	return writeGeneratedFile(mainPath, []byte(content))
}

func resolveModuleName(projectDir string) string {
	moduleName := filepath.Base(projectDir)
	if projectDir == "." {
		if pwd, err := os.Getwd(); err == nil {
			moduleName = filepath.Base(pwd)
		}
	}

	goModPath := filepath.Join(projectDir, "go.mod")
	if data, err := os.ReadFile(goModPath); err == nil {
		lines := strings.Split(string(data), "\n")
		if len(lines) > 0 {
			parts := strings.Fields(lines[0])
			if len(parts) >= 2 {
				moduleName = parts[1]
			}
		}
	}

	return moduleName
}

func writeGeneratedFile(path string, content []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}

	if filepath.Ext(path) == ".go" {
		formatted, err := format.Source(content)
		if err == nil {
			content = formatted
		}
	}

	return os.WriteFile(path, content, 0o644)
}

func render(tmplStr string, data ProjectData) (string, error) {
	t, err := template.New("").Parse(tmplStr)
	if err != nil {
		return "", err
	}
	var buf bytes.Buffer
	if err := t.Execute(&buf, data); err != nil {
		return "", err
	}
	return buf.String(), nil
}
