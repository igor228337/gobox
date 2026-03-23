package scaffold

import (
	"fmt"
	"path/filepath"
)

var AuthModuleGo = `package auth

import (
	"context"
	"crypto/ed25519"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"os"

	"github.com/labstack/echo/v5"

	"{{.Module}}/ent"
	"{{.Module}}/internal/config"
	"{{.Module}}/internal/handler"
	"{{.Module}}/internal/middleware"
	"{{.Module}}/internal/module"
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
`

var AuthHandlerGo = `package handler

import (
	"net/http"
	"strings"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/labstack/echo/v5"
	"golang.org/x/crypto/bcrypt"

	"{{.Module}}/ent"
	"{{.Module}}/ent/user"
)

const (
	accessTokenTTL  = 15 * time.Minute
	refreshTokenTTL = 7 * 24 * time.Hour
	roleAdmin       = "admin"
	roleUser        = "user"
	tokenTypeAccess = "access"
	tokenTypeRefresh = "refresh"
)

var authValidator = validator.New()

type AuthClaims struct {
	Role      string ` + "`" + `json:"role"` + "`" + `
	TokenType string ` + "`" + `json:"token_type"` + "`" + `
	jwt.RegisteredClaims
}

type AuthHandler struct {
	client     *ent.Client
	privateKey any
	publicKey  any
}

type RegisterRequest struct {
	Email    string ` + "`" + `json:"email" validate:"required,email"` + "`" + `
	Password string ` + "`" + `json:"password" validate:"required,min=8,max=72"` + "`" + `
	Role     string ` + "`" + `json:"role,omitempty" validate:"omitempty,oneof=user admin"` + "`" + `
}

type LoginRequest struct {
	Email    string ` + "`" + `json:"email" validate:"required,email"` + "`" + `
	Password string ` + "`" + `json:"password" validate:"required"` + "`" + `
}

type RefreshRequest struct {
	RefreshToken string ` + "`" + `json:"refresh_token" validate:"required"` + "`" + `
}

type AuthResponse struct {
	AccessToken  string      ` + "`" + `json:"access_token"` + "`" + `
	RefreshToken string      ` + "`" + `json:"refresh_token"` + "`" + `
	User         interface{} ` + "`" + `json:"user"` + "`" + `
}

type UserResponse struct {
	ID        string    ` + "`" + `json:"id"` + "`" + `
	Email     string    ` + "`" + `json:"email"` + "`" + `
	Role      string    ` + "`" + `json:"role"` + "`" + `
	Active    bool      ` + "`" + `json:"active"` + "`" + `
	CreatedAt time.Time ` + "`" + `json:"created_at"` + "`" + `
	UpdatedAt time.Time ` + "`" + `json:"updated_at"` + "`" + `
}

func NewAuthHandler(client *ent.Client, privateKey, publicKey any) *AuthHandler {
	return &AuthHandler{client: client, privateKey: privateKey, publicKey: publicKey}
}

func (h *AuthHandler) Register(e *echo.Echo) {
	group := e.Group("/auth")
	group.POST("/register", h.RegisterUser)
	group.POST("/login", h.Login)
	group.POST("/refresh", h.Refresh)
	group.GET("/me", h.Me)
}

func (h *AuthHandler) RegisterUser(c *echo.Context) error {
	var req RegisterRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request body"})
	}
	if err := authValidator.Struct(req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	email := strings.ToLower(strings.TrimSpace(req.Email))
	role := req.Role
	if role == "" {
		role = roleUser
	}

	exists, err := h.client.User.Query().Where(user.EmailEQ(email)).Exist(c.Request().Context())
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to check existing user"})
	}
	if exists {
		return c.JSON(http.StatusConflict, map[string]string{"error": "user already exists"})
	}

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to hash password"})
	}

	createdUser, err := h.client.User.Create().
		SetEmail(email).
		SetPasswordHash(string(passwordHash)).
		SetRole(user.Role(role)).
		SetActive(true).
		Save(c.Request().Context())
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to create user"})
	}

	accessToken, refreshToken, err := h.issueTokenPair(createdUser.ID.String(), string(createdUser.Role))
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to issue token pair"})
	}

	return c.JSON(http.StatusCreated, AuthResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		User:         toUserResponse(createdUser),
	})
}

func (h *AuthHandler) Login(c *echo.Context) error {
	var req LoginRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request body"})
	}
	if err := authValidator.Struct(req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	email := strings.ToLower(strings.TrimSpace(req.Email))
	account, err := h.client.User.Query().Where(user.EmailEQ(email)).Only(c.Request().Context())
	if err != nil {
		if ent.IsNotFound(err) {
			return c.JSON(http.StatusUnauthorized, map[string]string{"error": "invalid email or password"})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to load user"})
	}
	if !account.Active {
		return c.JSON(http.StatusForbidden, map[string]string{"error": "user is disabled"})
	}
	if err := bcrypt.CompareHashAndPassword([]byte(account.PasswordHash), []byte(req.Password)); err != nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "invalid email or password"})
	}

	accessToken, refreshToken, err := h.issueTokenPair(account.ID.String(), string(account.Role))
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to issue token pair"})
	}

	return c.JSON(http.StatusOK, AuthResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		User:         toUserResponse(account),
	})
}

func (h *AuthHandler) Refresh(c *echo.Context) error {
	var req RefreshRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request body"})
	}
	if err := authValidator.Struct(req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	claims := &AuthClaims{}
	parsedToken, err := jwt.ParseWithClaims(req.RefreshToken, claims, func(token *jwt.Token) (any, error) {
		return h.publicKey, nil
	})
	if err != nil || !parsedToken.Valid || claims.TokenType != tokenTypeRefresh {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "invalid refresh token"})
	}

	userID, err := uuid.Parse(claims.Subject)
	if err != nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "invalid subject"})
	}

	account, err := h.client.User.Get(c.Request().Context(), userID)
	if err != nil {
		if ent.IsNotFound(err) {
			return c.JSON(http.StatusUnauthorized, map[string]string{"error": "user not found"})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to load user"})
	}
	if !account.Active {
		return c.JSON(http.StatusForbidden, map[string]string{"error": "user is disabled"})
	}

	accessToken, refreshToken, err := h.issueTokenPair(account.ID.String(), string(account.Role))
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to issue token pair"})
	}

	return c.JSON(http.StatusOK, AuthResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		User:         toUserResponse(account),
	})
}

func (h *AuthHandler) Me(c *echo.Context) error {
	userIDValue := c.Get("user_id")
	userID, ok := userIDValue.(string)
	if !ok || userID == "" {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "missing user context"})
	}

	parsedID, err := uuid.Parse(userID)
	if err != nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "invalid user id"})
	}

	account, err := h.client.User.Get(c.Request().Context(), parsedID)
	if err != nil {
		if ent.IsNotFound(err) {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "user not found"})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to load user"})
	}

	return c.JSON(http.StatusOK, toUserResponse(account))
}

func (h *AuthHandler) issueTokenPair(userID, role string) (string, string, error) {
	accessToken, err := h.generateToken(userID, role, tokenTypeAccess, accessTokenTTL)
	if err != nil {
		return "", "", err
	}
	refreshToken, err := h.generateToken(userID, role, tokenTypeRefresh, refreshTokenTTL)
	if err != nil {
		return "", "", err
	}
	return accessToken, refreshToken, nil
}

func (h *AuthHandler) generateToken(userID, role, tokenType string, ttl time.Duration) (string, error) {
	claims := AuthClaims{
		Role:      role,
		TokenType: tokenType,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   userID,
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(ttl)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodEdDSA, claims)
	return token.SignedString(h.privateKey)
}

func toUserResponse(account *ent.User) UserResponse {
	return UserResponse{
		ID:        account.ID.String(),
		Email:     account.Email,
		Role:      string(account.Role),
		Active:    account.Active,
		CreatedAt: account.CreatedAt,
		UpdatedAt: account.UpdatedAt,
	}
}
`

var AuthMiddlewareGo = `package middleware

import (
	"net/http"
	"strings"

	"github.com/golang-jwt/jwt/v5"
	"github.com/labstack/echo/v5"
)

type AuthClaims struct {
	Role      string ` + "`" + `json:"role"` + "`" + `
	TokenType string ` + "`" + `json:"token_type"` + "`" + `
	jwt.RegisteredClaims
}

func JWTAuth(publicKey any, skipPaths ...string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			path := c.Request().URL.Path
			for _, skipPath := range skipPaths {
				if strings.HasPrefix(path, skipPath) {
					return next(c)
				}
			}

			authorization := c.Request().Header.Get("Authorization")
			if authorization == "" || !strings.HasPrefix(authorization, "Bearer ") {
				return c.JSON(http.StatusUnauthorized, map[string]string{"error": "missing bearer token"})
			}

			tokenString := strings.TrimPrefix(authorization, "Bearer ")
			claims := &AuthClaims{}
			parsedToken, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (any, error) {
				return publicKey, nil
			})
			if err != nil || !parsedToken.Valid || claims.TokenType != "access" {
				return c.JSON(http.StatusUnauthorized, map[string]string{"error": "invalid access token"})
			}

			c.Set("user_id", claims.Subject)
			c.Set("user_role", claims.Role)
			return next(c)
		}
	}
}
`

var EntSchemaUserGo = `package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/field"
	"github.com/google/uuid"
)

type User struct {
	ent.Schema
}

func (User) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).
			Default(uuid.New).
			Immutable(),
		field.String("email").
			Unique().
			NotEmpty(),
		field.String("password_hash").
			NotEmpty().
			Sensitive(),
		field.Enum("role").
			Values("user", "admin").
			Default("user"),
		field.Bool("active").
			Default(true),
		field.Time("created_at").
			Default(time.Now).
			Immutable(),
		field.Time("updated_at").
			Default(time.Now).
			UpdateDefault(time.Now),
	}
}

func (User) Edges() []ent.Edge {
	return nil
}
`

var EntGenerateGo = `package ent

//go:generate go run -mod=mod entgo.io/ent/cmd/ent generate ./schema
`

func ScaffoldAuth(projectDir, moduleName string) error {
	data := ProjectData{
		Name:   filepath.Base(projectDir),
		Module: resolveModuleName(projectDir),
	}

	templates := map[string]string{
		"internal/handler/auth.go":        AuthHandlerGo,
		"internal/middleware/jwt_auth.go": AuthMiddlewareGo,
		"ent/schema/user.go":              EntSchemaUserGo,
		"ent/generate.go":                 EntGenerateGo,
	}

	for path, tmplStr := range templates {
		content, err := render(tmplStr, data)
		if err != nil {
			return fmt.Errorf("render %s: %w", path, err)
		}
		fullPath := filepath.Join(projectDir, path)
		if err := writeGeneratedFile(fullPath, []byte(content)); err != nil {
			return fmt.Errorf("write %s: %w", path, err)
		}
	}

	if err := EnsureJWTKeys(projectDir); err != nil {
		return err
	}

	fmt.Println("  Generated Ed25519 key pair in certs/")
	fmt.Println("  Scaffolded Ent auth with roles, bcrypt passwords, and JWT access/refresh flow")

	return nil
}
