package scaffold

import (
	"crypto/ed25519"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"os"
	"path/filepath"
)

var AuthHandlerGo = `package handler

import (
"net/http"
"time"

"github.com/golang-jwt/jwt/v5"
"github.com/labstack/echo/v5"
)

type AuthHandler struct {
privateKey any
publicKey  any
}

func NewAuthHandler(privateKey, publicKey any) *AuthHandler {
return &AuthHandler{privateKey: privateKey, publicKey: publicKey}
}

func (h *AuthHandler) Register(e *echo.Echo) {
g := e.Group("/auth")
g.POST("/login", h.Login)
g.POST("/refresh", h.Refresh)
}

func (h *AuthHandler) Login(c echo.Context) error {
var req struct {
Email    string ` + "`" + `json:"email"` + "`" + `
Password string ` + "`" + `json:"password"` + "`" + `
}
if err := c.Bind(&req); err != nil {
return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
}

// TODO: validate credentials against your UserRepository

token, err := h.generateToken(req.Email, 24*time.Hour)
if err != nil {
return c.JSON(http.StatusInternalServerError, map[string]string{"error": "token generation failed"})
}

refresh, err := h.generateToken(req.Email, 7*24*time.Hour)
if err != nil {
return c.JSON(http.StatusInternalServerError, map[string]string{"error": "token generation failed"})
}

return c.JSON(http.StatusOK, map[string]string{
"access_token":  token,
"refresh_token": refresh,
})
}

func (h *AuthHandler) Refresh(c echo.Context) error {
var req struct {
Token string ` + "`" + `json:"refresh_token"` + "`" + `
}
if err := c.Bind(&req); err != nil {
return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
}

claims := &jwt.RegisteredClaims{}
parsed, err := jwt.ParseWithClaims(req.Token, claims, func(t *jwt.Token) (any, error) {
return h.publicKey, nil
})
if err != nil || !parsed.Valid {
return c.JSON(http.StatusUnauthorized, map[string]string{"error": "invalid refresh token"})
}

token, err := h.generateToken(claims.Subject, 24*time.Hour)
if err != nil {
return c.JSON(http.StatusInternalServerError, map[string]string{"error": "token generation failed"})
}

return c.JSON(http.StatusOK, map[string]string{
"access_token": token,
})
}

func (h *AuthHandler) generateToken(subject string, expiry time.Duration) (string, error) {
claims := jwt.RegisteredClaims{
Subject:   subject,
ExpiresAt: jwt.NewNumericDate(time.Now().Add(expiry)),
IssuedAt:  jwt.NewNumericDate(time.Now()),
}
token := jwt.NewWithClaims(jwt.SigningMethodEdDSA, claims)
return token.SignedString(h.privateKey)
}
`

var AuthMiddlewareGo = `package middleware

import (
"net/http"
"strings"

"github.com/golang-jwt/jwt/v5"
"github.com/labstack/echo/v5"
)

func JWTAuth(publicKey any) echo.MiddlewareFunc {
return func(next echo.HandlerFunc) echo.HandlerFunc {
return func(c echo.Context) error {
auth := c.Request().Header.Get("Authorization")
if auth == "" || !strings.HasPrefix(auth, "Bearer ") {
return c.JSON(http.StatusUnauthorized, map[string]string{"error": "missing token"})
}

tokenStr := strings.TrimPrefix(auth, "Bearer ")
claims := &jwt.RegisteredClaims{}
parsed, err := jwt.ParseWithClaims(tokenStr, claims, func(t *jwt.Token) (any, error) {
return publicKey, nil
})
if err != nil || !parsed.Valid {
return c.JSON(http.StatusUnauthorized, map[string]string{"error": "invalid token"})
}

c.Set("user_id", claims.Subject)
return next(c)
}
}
}
`

var AuthMigrationUp = `CREATE TABLE IF NOT EXISTS users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email VARCHAR(255) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_users_email ON users(email);
`

var AuthMigrationDown = `DROP TABLE IF EXISTS users;
`

func ScaffoldAuth(projectDir, moduleName string) error {
	files := map[string]string{
		"internal/handler/auth.go":        AuthHandlerGo,
		"internal/middleware/jwt_auth.go": AuthMiddlewareGo,
	}

	for path, content := range files {
		fullPath := filepath.Join(projectDir, path)
		os.MkdirAll(filepath.Dir(fullPath), 0o755)
		if err := os.WriteFile(fullPath, []byte(content), 0o644); err != nil {
			return fmt.Errorf("write %s: %w", path, err)
		}
	}

	migDir := filepath.Join(projectDir, "migrations")
	os.MkdirAll(migDir, 0o755)
	os.WriteFile(filepath.Join(migDir, "000001_create_users.up.sql"), []byte(AuthMigrationUp), 0o644)
	os.WriteFile(filepath.Join(migDir, "000001_create_users.down.sql"), []byte(AuthMigrationDown), 0o644)

	certsDir := filepath.Join(projectDir, "certs")
	os.MkdirAll(certsDir, 0o755)

	pub, priv, err := ed25519.GenerateKey(nil)
	if err != nil {
		return fmt.Errorf("generate ed25519 keys: %w", err)
	}

	privBytes, err := x509.MarshalPKCS8PrivateKey(priv)
	if err != nil {
		return fmt.Errorf("marshal private key: %w", err)
	}
	privPem := pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: privBytes})
	os.WriteFile(filepath.Join(certsDir, "private.pem"), privPem, 0o600)

	pubBytes, err := x509.MarshalPKIXPublicKey(pub)
	if err != nil {
		return fmt.Errorf("marshal public key: %w", err)
	}
	pubPem := pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: pubBytes})
	os.WriteFile(filepath.Join(certsDir, "public.pem"), pubPem, 0o644)

	fmt.Println("  Generated Ed25519 key pair in certs/")
	fmt.Println("  Created auth handler, JWT middleware, and user migration")

	return nil
}
