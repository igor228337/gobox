package app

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

	"finalstack/internal/config"
	"finalstack/internal/handler"
	"finalstack/internal/module"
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
