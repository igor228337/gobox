package main

import (
	"log"

	"finalstack/internal/app"
	"finalstack/internal/config"

	_ "finalstack/internal/modules/auth"
	_ "finalstack/internal/modules/database"
	_ "finalstack/internal/modules/metrics"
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
