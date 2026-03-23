package module

import "gobox/internal/config"

type Configurable interface {
	SetConfig(cfg *config.Config)
}
