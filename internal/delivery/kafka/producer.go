package kafka

import (
	"context"
	"encoding/json"
	"simple_project/internal/configs"
	"simple_project/internal/dto"
	"strings"
	"time"

	"github.com/segmentio/kafka-go"
)

type KafkaProducer struct {
	writer *kafka.Writer
}

func NewProducer(cfg *configs.AppProps) *KafkaProducer {
	return &KafkaProducer{
		writer: &kafka.Writer{
			Addr:         kafka.TCP(strings.Split(cfg.KafkaBrokers, ",")...),
			Topic:        cfg.KafkaTopic,
			Balancer:     &kafka.LeastBytes{},
			RequiredAcks: kafka.RequireAll,
			Async:        false,
			BatchTimeout: 10 * time.Millisecond,
			WriteTimeout: 10 * time.Second,
			ReadTimeout:  10 * time.Second,
		},
	}
}

func (p *KafkaProducer) SendJSON(ctx context.Context, key []byte, v any) error {
	value, err := json.Marshal(v)
	if err != nil {
		return err
	}
	return p.SendRaw(ctx, &dto.KafkaMessage{Key: key, Value: value})
}

func (p *KafkaProducer) SendRaw(ctx context.Context, message *dto.KafkaMessage) error {
	return p.writer.WriteMessages(ctx,
		kafka.Message{
			Key:   message.Key,
			Value: message.Value,
			Time:  time.Now(),
		},
	)
}

func (p *KafkaProducer) Close() error {
	return p.writer.Close()
}
