package module

import (
	"finalstack/internal/config"
	"github.com/labstack/echo/v5"
)

type Configurable interface {
	SetConfig(cfg *config.Config)
}

type EchoAware interface {
	SetEcho(e *echo.Echo)
}
