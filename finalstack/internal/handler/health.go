package handler

import (
	"context"
	"net/http"
	"time"

	"github.com/labstack/echo/v5"

	"finalstack/internal/module"
)

func RegisterHealth(e *echo.Echo, modules []module.Module) {
	e.GET("/health", func(c *echo.Context) error {
		ctx, cancel := context.WithTimeout(c.Request().Context(), 5*time.Second)
		defer cancel()

		status := map[string]string{}
		healthy := true

		for _, mod := range modules {
			if hc, ok := mod.(module.HealthChecker); ok {
				if err := hc.Health(ctx); err != nil {
					status[mod.Name()] = err.Error()
					healthy = false
				} else {
					status[mod.Name()] = "ok"
				}
			}
		}

		result := map[string]any{
			"status":  "ok",
			"modules": status,
		}

		if !healthy {
			result["status"] = "degraded"
			return c.JSON(http.StatusServiceUnavailable, result)
		}

		return c.JSON(http.StatusOK, result)
	})
}
