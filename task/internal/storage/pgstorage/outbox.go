package pgstorage

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	events "github.com/student/go-task-tracker/internal/models"
	outbox "github.com/student/go-task-tracker/internal/storage/pgstorage"
	"github.com/student/go-task-tracker/task/internal/models"
)

func (s *PGStorage) Outbox() *outbox.OutboxStorage {
	return outbox.NewOutboxStorage(s.pool, `
		SELECT event_id::text, task_id::text, payload->>'type', payload::text
		FROM outbox WHERE published_at IS NULL
		ORDER BY position LIMIT 1 FOR UPDATE`)
}

func appendEvent(ctx context.Context, tx pgx.Tx, eventType string, task models.Task) error {
	event := events.TaskEvent{
		EventID: uuid.NewString(), Type: eventType, TaskID: task.ID,
		UserID: task.UserID, Status: task.Status, Version: task.Version,
	}
	payload, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("encode event: %w", err)
	}
	_, err = tx.Exec(ctx, `INSERT INTO outbox (event_id, task_id, payload)
		VALUES ($1::text::uuid, $2::text::uuid, $3::text::jsonb)`, event.EventID, event.TaskID, string(payload))
	if err != nil {
		return fmt.Errorf("insert outbox event: %w", err)
	}
	return nil
}
