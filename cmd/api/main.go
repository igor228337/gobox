package main

import (
	"log"

	"gobox/internal/app"
	"gobox/internal/config"

	_ "gobox/internal/modules/database"
	_ "gobox/internal/modules/grpc"
	_ "gobox/internal/modules/kafka"
	_ "gobox/internal/modules/nats"
	_ "gobox/internal/modules/redis"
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
