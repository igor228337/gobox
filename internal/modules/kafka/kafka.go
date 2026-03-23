package kafka

import (
	"context"
	"fmt"
	"strings"

	kafkago "github.com/segmentio/kafka-go"

	"gobox/internal/config"
	"gobox/internal/module"
)

func init() {
	module.Register("kafka", func() module.Module {
		return &Kafka{}
	})
}

type Kafka struct {
	cfg     *config.Config
	brokers []string
}

func (k *Kafka) Name() string { return "kafka" }

func (k *Kafka) Init(_ context.Context) error { return nil }

func (k *Kafka) SetConfig(cfg *config.Config) { k.cfg = cfg }

func (k *Kafka) Start(ctx context.Context) error {
	b := k.cfg.KafkaBrokers
	if b == "" {
		b = "localhost:9092"
	}
	k.brokers = strings.Split(b, ",")
	conn, err := kafkago.DialContext(ctx, "tcp", k.brokers[0])
	if err != nil {
		return fmt.Errorf("kafka dial: %w", err)
	}
	return conn.Close()
}

func (k *Kafka) Stop(_ context.Context) error { return nil }

func (k *Kafka) Health(ctx context.Context) error {
	conn, err := kafkago.DialContext(ctx, "tcp", k.brokers[0])
	if err != nil {
		return err
	}
	return conn.Close()
}

func (k *Kafka) NewWriter(topic string) *kafkago.Writer {
	return &kafkago.Writer{
		Addr:     kafkago.TCP(k.brokers...),
		Topic:    topic,
		Balancer: &kafkago.LeastBytes{},
	}
}

func (k *Kafka) NewReader(topic, groupID string) *kafkago.Reader {
	return kafkago.NewReader(kafkago.ReaderConfig{
		Brokers: k.brokers,
		Topic:   topic,
		GroupID: groupID,
	})
}
