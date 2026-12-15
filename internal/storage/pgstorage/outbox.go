package pgstorage

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/student/go-task-tracker/internal/models"
)

type OutboxStorage struct {
	pool *pgxpool.Pool
	next string
}

func NewOutboxStorage(pool *pgxpool.Pool, next string) *OutboxStorage {
	return &OutboxStorage{pool: pool, next: next}
}

func (s *OutboxStorage) WithNextEvent(ctx context.Context, send func(context.Context, models.OutboxMessage) error) (models.OutboxMessage, bool, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return models.OutboxMessage{}, false, fmt.Errorf("begin outbox publish: %w", err)
	}
	defer tx.Rollback(ctx)

	var message models.OutboxMessage
	err = tx.QueryRow(ctx, s.next).Scan(&message.ID, &message.Key, &message.Type, &message.Payload)
	if errors.Is(err, pgx.ErrNoRows) {
		return models.OutboxMessage{}, false, nil
	}
	if err != nil {
		return models.OutboxMessage{}, false, fmt.Errorf("read outbox: %w", err)
	}
	if err := send(ctx, message); err != nil {
		return models.OutboxMessage{}, false, fmt.Errorf("publish event %s: %w", message.ID, err)
	}
	if _, err := tx.Exec(ctx, `UPDATE outbox SET published_at = now() WHERE event_id = $1::text::uuid`, message.ID); err != nil {
		return models.OutboxMessage{}, false, fmt.Errorf("mark event %s published: %w", message.ID, err)
	}
	if err := tx.Commit(ctx); err != nil {
		return models.OutboxMessage{}, false, fmt.Errorf("commit published event %s: %w", message.ID, err)
	}

	return message, true, nil
}
