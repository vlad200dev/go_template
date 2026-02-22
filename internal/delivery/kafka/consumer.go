package kafka

import (
	"context"
	"errors"
	"log"
	"simple_project/internal/configs"
	"strings"
	"time"

	"github.com/segmentio/kafka-go"
)

type KafkaConsumer struct {
	reader *kafka.Reader
}

func NewConsumer(cfg *configs.AppProps) *KafkaConsumer {
	r := kafka.NewReader(kafka.ReaderConfig{
		Brokers:  strings.Split(cfg.KafkaBrokers, ","),
		Topic:    cfg.KafkaTopic,
		GroupID:  cfg.KafkaGroupID,
		MinBytes: 1,
		MaxBytes: 10e6,
		Dialer: &kafka.Dialer{
			Timeout:   10 * time.Second,
			DualStack: true,
		},
	})

	return &KafkaConsumer{
		reader: r,
	}
}

func (c *KafkaConsumer) Start(ctx context.Context) {
	go c.consume(ctx)
}

func (c *KafkaConsumer) consume(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			log.Println("kafka consumer stopped")
			return
		default:
			m, err := c.reader.ReadMessage(ctx)
			if err != nil {
				if errors.Is(err, context.Canceled) {
					return
				}
				log.Printf("kafka read error: %v", err)
				continue
			}

			log.Printf("kafka message: topic=%s partition=%d offset=%d value=%s",
				m.Topic,
				m.Partition,
				m.Offset,
				string(m.Value),
			)
		}
	}
}

func (c *KafkaConsumer) Close() error {
	return c.reader.Close()
}
