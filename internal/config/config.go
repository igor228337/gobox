package config

import (
	"fmt"
	"strings"

	"github.com/spf13/viper"
)

type Config struct {
	Name    string   `mapstructure:"name"`
	Server  Server   `mapstructure:"server"`
	Modules []string `mapstructure:"modules"`

	DatabaseURL      string `mapstructure:"database_url"`
	DatabaseTLS      bool   `mapstructure:"database_tls"`
	PgBouncerEnabled bool   `mapstructure:"pgbouncer_enabled"`
	PgBouncerPort    int    `mapstructure:"pgbouncer_port"`

	RedisURL  string `mapstructure:"redis_url"`
	RedisTLS  bool   `mapstructure:"redis_tls"`
	RedisPass string `mapstructure:"redis_password"`

	NatsURL      string `mapstructure:"nats_url"`
	KafkaBrokers string `mapstructure:"kafka_brokers"`
	GRPCPort     string `mapstructure:"grpc_port"`

	JWTPrivateKey string `mapstructure:"jwt_private_key"`
	JWTPublicKey  string `mapstructure:"jwt_public_key"`

	SwaggerEnabled bool   `mapstructure:"swagger_enabled"`
	MetricsPort    string `mapstructure:"metrics_port"`
}

type Server struct {
	Host string `mapstructure:"host"`
	Port int    `mapstructure:"port"`
}

func Load(path string) (*Config, error) {
	v := viper.New()

	v.SetConfigFile(path)
	v.SetConfigType("yaml")

	v.SetDefault("server.host", "0.0.0.0")
	v.SetDefault("server.port", 8080)
	v.SetDefault("grpc_port", "9090")
	v.SetDefault("pgbouncer_port", 6432)
	v.SetDefault("swagger_enabled", true)
	v.SetDefault("metrics_port", "2112")

	v.AutomaticEnv()
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	v.SetEnvPrefix("")
	for _, binding := range []struct {
		key string
		env string
	}{
		{key: "server.host", env: "SERVER_HOST"},
		{key: "server.port", env: "SERVER_PORT"},
		{key: "database_url", env: "DATABASE_URL"},
		{key: "database_tls", env: "DATABASE_TLS"},
		{key: "redis_url", env: "REDIS_URL"},
		{key: "redis_tls", env: "REDIS_TLS"},
		{key: "redis_password", env: "REDIS_PASSWORD"},
		{key: "nats_url", env: "NATS_URL"},
		{key: "kafka_brokers", env: "KAFKA_BROKERS"},
		{key: "grpc_port", env: "GRPC_PORT"},
		{key: "jwt_private_key", env: "JWT_PRIVATE_KEY"},
		{key: "jwt_public_key", env: "JWT_PUBLIC_KEY"},
		{key: "pgbouncer_enabled", env: "PGBOUNCER_ENABLED"},
		{key: "pgbouncer_port", env: "PGBOUNCER_PORT"},
		{key: "swagger_enabled", env: "SWAGGER_ENABLED"},
		{key: "metrics_port", env: "METRICS_PORT"},
	} {
		if err := v.BindEnv(binding.key, binding.env); err != nil {
			return nil, fmt.Errorf("bind env %s: %w", binding.key, err)
		}
	}

	if err := v.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("read config: %w", err)
	}

	cfg := &Config{}
	if err := v.Unmarshal(cfg); err != nil {
		return nil, fmt.Errorf("unmarshal config: %w", err)
	}

	return cfg, nil
}
