package redis

import (
	"context"
	"crypto/tls"

	goredis "github.com/redis/go-redis/v9"

	"gobox/internal/config"
	"gobox/internal/module"
)

func init() {
	module.Register("redis", func() module.Module {
		return &Redis{}
	})
}

type Redis struct {
	cfg    *config.Config
	client *goredis.Client
}

func (r *Redis) Name() string { return "redis" }

func (r *Redis) Init(_ context.Context) error { return nil }

func (r *Redis) SetConfig(cfg *config.Config) { r.cfg = cfg }

func (r *Redis) Start(ctx context.Context) error {
	addr := r.cfg.RedisURL
	if addr == "" {
		addr = "localhost:6379"
	}
	opts := &goredis.Options{
		Addr:     addr,
		Password: r.cfg.RedisPass,
	}
	if r.cfg.RedisTLS {
		opts.TLSConfig = &tls.Config{MinVersion: tls.VersionTLS12}
	}
	r.client = goredis.NewClient(opts)
	return r.client.Ping(ctx).Err()
}

func (r *Redis) Stop(_ context.Context) error {
	if r.client != nil {
		return r.client.Close()
	}
	return nil
}

func (r *Redis) Health(ctx context.Context) error {
	return r.client.Ping(ctx).Err()
}

func (r *Redis) Client() *goredis.Client {
	return r.client
}
