package auth

import (
	"context"
	"crypto/ed25519"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"os"

	"github.com/labstack/echo/v5"

	"finalstack/ent"
	"finalstack/internal/config"
	"finalstack/internal/handler"
	"finalstack/internal/middleware"
	"finalstack/internal/module"
)

func init() {
	module.Register("auth", func() module.Module {
		return &Auth{}
	})
}

type Auth struct {
	cfg        *config.Config
	echo       *echo.Echo
	client     *ent.Client
	privateKey ed25519.PrivateKey
	publicKey  ed25519.PublicKey
}

func (a *Auth) Name() string { return "auth" }

func (a *Auth) Init(_ context.Context) error {
	return nil
}

func (a *Auth) SetConfig(cfg *config.Config) {
	a.cfg = cfg
}

func (a *Auth) SetEcho(e *echo.Echo) {
	a.echo = e
}

func (a *Auth) Start(ctx context.Context) error {
	if a.cfg.DatabaseURL == "" {
		return fmt.Errorf("DATABASE_URL is required for auth module")
	}

	privateKey, publicKey, err := loadJWTKeys(a.cfg.JWTPrivateKey, a.cfg.JWTPublicKey)
	if err != nil {
		return err
	}
	a.privateKey = privateKey
	a.publicKey = publicKey

	client, err := ent.Open("pgx", a.cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("open ent client: %w", err)
	}
	if err := client.Schema.Create(ctx); err != nil {
		return fmt.Errorf("migrate auth schema: %w", err)
	}
	a.client = client

	authHandler := handler.NewAuthHandler(client, a.privateKey, a.publicKey)
	authHandler.Register(a.echo)
	a.echo.Use(middleware.JWTAuth(a.publicKey, "/auth/login", "/auth/register", "/auth/refresh", "/health", "/docs", "/metrics"))

	return nil
}

func (a *Auth) Stop(_ context.Context) error {
	if a.client != nil {
		return a.client.Close()
	}
	return nil
}

func loadJWTKeys(privatePath, publicPath string) (ed25519.PrivateKey, ed25519.PublicKey, error) {
	privatePEM, err := os.ReadFile(privatePath)
	if err != nil {
		return nil, nil, fmt.Errorf("read private key: %w", err)
	}
	publicPEM, err := os.ReadFile(publicPath)
	if err != nil {
		return nil, nil, fmt.Errorf("read public key: %w", err)
	}

	privateBlock, _ := pem.Decode(privatePEM)
	if privateBlock == nil {
		return nil, nil, fmt.Errorf("decode private key pem")
	}
	privateKeyAny, err := x509.ParsePKCS8PrivateKey(privateBlock.Bytes)
	if err != nil {
		return nil, nil, fmt.Errorf("parse private key: %w", err)
	}
	privateKey, ok := privateKeyAny.(ed25519.PrivateKey)
	if !ok {
		return nil, nil, fmt.Errorf("private key is not Ed25519")
	}

	publicBlock, _ := pem.Decode(publicPEM)
	if publicBlock == nil {
		return nil, nil, fmt.Errorf("decode public key pem")
	}
	publicKeyAny, err := x509.ParsePKIXPublicKey(publicBlock.Bytes)
	if err != nil {
		return nil, nil, fmt.Errorf("parse public key: %w", err)
	}
	publicKey, ok := publicKeyAny.(ed25519.PublicKey)
	if !ok {
		return nil, nil, fmt.Errorf("public key is not Ed25519")
	}

	return privateKey, publicKey, nil
}
