package scaffold

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"text/template"
)

type ProjectData struct {
	Name   string
	Module string
}

func CreateProject(name string) error {
	data := ProjectData{
		Name:   name,
		Module: name,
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
		"internal/modules/database",
		"internal/modules/redis",
		"internal/modules/nats",
		"internal/modules/kafka",
		"internal/modules/grpc",
		"internal/apperr",
		"migrations",
		"docker/pgbouncer",
		"docs",
		"certs",
	}

	for _, dir := range dirs {
		if err := os.MkdirAll(filepath.Join(name, dir), 0o755); err != nil {
			return fmt.Errorf("create dir %s: %w", dir, err)
		}
	}

	files := map[string]string{
		"gobox.yml":                          GoboxYML,
		".env.example":                       EnvExample,
		".gitignore":                         Gitignore,
		".dockerignore":                      Dockerignore,
		"docker/Dockerfile":                  Dockerfile,
		"cmd/api/main.go":                    MainGo,
		"internal/domain/user.go":            DomainUserGo,
		"internal/domain/user_repository.go": DomainUserRepoGo,
		"Taskfile.yml":                       TaskfileYML,
		"docker/pgbouncer/pgbouncer.ini":     PgBouncerINI,
		"docker/pgbouncer/userlist.txt":      PgBouncerUserlist,
	}

	for path, tmplStr := range files {
		content, err := render(tmplStr, data)
		if err != nil {
			return fmt.Errorf("render %s: %w", path, err)
		}
		fullPath := filepath.Join(name, path)
		if err := os.WriteFile(fullPath, []byte(content), 0o644); err != nil {
			return fmt.Errorf("write %s: %w", path, err)
		}
	}

	gitkeeps := []string{
		"migrations/.gitkeep",
		"docs/.gitkeep",
		"certs/.gitkeep",
	}
	for _, gk := range gitkeeps {
		os.WriteFile(filepath.Join(name, gk), []byte(""), 0o644)
	}

	return nil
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
