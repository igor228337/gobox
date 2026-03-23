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
	v.BindEnv("server.host", "SERVER_HOST")
	v.BindEnv("server.port", "SERVER_PORT")
	v.BindEnv("database_url", "DATABASE_URL")
	v.BindEnv("database_tls", "DATABASE_TLS")
	v.BindEnv("redis_url", "REDIS_URL")
	v.BindEnv("redis_tls", "REDIS_TLS")
	v.BindEnv("redis_password", "REDIS_PASSWORD")
	v.BindEnv("nats_url", "NATS_URL")
	v.BindEnv("kafka_brokers", "KAFKA_BROKERS")
	v.BindEnv("grpc_port", "GRPC_PORT")
	v.BindEnv("jwt_private_key", "JWT_PRIVATE_KEY")
	v.BindEnv("jwt_public_key", "JWT_PUBLIC_KEY")
	v.BindEnv("pgbouncer_enabled", "PGBOUNCER_ENABLED")
	v.BindEnv("pgbouncer_port", "PGBOUNCER_PORT")
	v.BindEnv("swagger_enabled", "SWAGGER_ENABLED")
	v.BindEnv("metrics_port", "METRICS_PORT")

	if err := v.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("read config: %w", err)
	}

	cfg := &Config{}
	if err := v.Unmarshal(cfg); err != nil {
		return nil, fmt.Errorf("unmarshal config: %w", err)
	}

	return cfg, nil
}
