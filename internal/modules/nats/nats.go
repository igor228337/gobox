package nats

import (
	"context"
	"fmt"

	natsgo "github.com/nats-io/nats.go"

	"gobox/internal/config"
	"gobox/internal/module"
)

func init() {
	module.Register("nats", func() module.Module {
		return &NATS{}
	})
}

type NATS struct {
	cfg  *config.Config
	conn *natsgo.Conn
}

func (n *NATS) Name() string { return "nats" }

func (n *NATS) Init(_ context.Context) error { return nil }

func (n *NATS) SetConfig(cfg *config.Config) { n.cfg = cfg }

func (n *NATS) Start(_ context.Context) error {
	url := n.cfg.NatsURL
	if url == "" {
		url = natsgo.DefaultURL
	}
	conn, err := natsgo.Connect(url)
	if err != nil {
		return fmt.Errorf("connect nats: %w", err)
	}
	n.conn = conn
	return nil
}

func (n *NATS) Stop(_ context.Context) error {
	if n.conn != nil {
		n.conn.Close()
	}
	return nil
}

func (n *NATS) Health(_ context.Context) error {
	if n.conn == nil || !n.conn.IsConnected() {
		return fmt.Errorf("nats not connected")
	}
	return nil
}

func (n *NATS) Conn() *natsgo.Conn {
	return n.conn
}
