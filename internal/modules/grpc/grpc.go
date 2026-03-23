package grpc

import (
	"context"
	"fmt"
	"log/slog"
	"net"

	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"

	"gobox/internal/config"
	"gobox/internal/module"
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

func (g *GRPC) Name() string { return "grpc" }

func (g *GRPC) Init(_ context.Context) error { return nil }

func (g *GRPC) SetConfig(cfg *config.Config) { g.cfg = cfg }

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
