package middleware

import (
	"net/http"
	"strings"

	"github.com/golang-jwt/jwt/v5"
	"github.com/labstack/echo/v5"
)

type AuthClaims struct {
	Role      string `json:"role"`
	TokenType string `json:"token_type"`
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
