package producer

import (
	"context"
	"time"

	"github.com/segmentio/kafka-go"
	"github.com/student/go-task-tracker/academic/internal/models"
	"go.uber.org/zap"
)

type OutboxStorage interface {
	WithNextEvent(context.Context, func(context.Context, models.OutboxMessage) error) (models.OutboxMessage, bool, error)
}

type OutboxPublisher struct {
	storage  OutboxStorage
	eventLog string
	keyLog   string
	writer   *kafka.Writer
	log      *zap.Logger
}

func NewOutboxPublisher(storage OutboxStorage, brokers []string, topic, eventLog, keyLog string, logger *zap.Logger) *OutboxPublisher {
	return &OutboxPublisher{
		storage: storage, eventLog: eventLog, keyLog: keyLog,
		writer: newKafkaWriter(brokers, topic), log: logger,
	}
}

func (p *OutboxPublisher) Close() error {
	return p.writer.Close()
}

func newKafkaWriter(brokers []string, topic string) *kafka.Writer {
	return &kafka.Writer{
		Addr:         kafka.TCP(brokers...),
		Topic:        topic,
		Balancer:     &kafka.Hash{},
		RequiredAcks: kafka.RequireAll,
		BatchTimeout: 50 * time.Millisecond,
	}
}

func (p *OutboxPublisher) Run(ctx context.Context) {
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()
	for ctx.Err() == nil {
		attempt, cancel := context.WithTimeout(ctx, 10*time.Second)
		published, err := p.publishNext(attempt)
		cancel()
		if err != nil && ctx.Err() == nil {
			p.log.Warn("outbox_publish_failed", zap.Error(err))
		}
		if published {
			continue
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (p *OutboxPublisher) publishNext(ctx context.Context) (bool, error) {
	message, published, err := p.storage.WithNextEvent(ctx, func(ctx context.Context, message models.OutboxMessage) error {
		return p.writer.WriteMessages(ctx, kafka.Message{Key: []byte(message.Key), Value: []byte(message.Payload)})
	})
	if published {
		p.log.Info(p.eventLog, zap.String("event_id", message.ID), zap.String(p.keyLog, message.Key), zap.String("event_type", message.Type))
	}
	return published, err
}
