package pgstorage

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/student/go-task-tracker/task/internal/models"
)

func (r *PGStorage) UpdateTaskStatus(ctx context.Context, id, status string) (models.Task, error) {
	var task models.Task
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		current, err := scanTask(tx.QueryRow(ctx, `
			SELECT id::text, user_id::text, title, status, version FROM tasks
			WHERE id = $1::text::uuid FOR UPDATE`, id))
		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("%w: task", models.ErrNotFound)
		}
		if err != nil {
			return fmt.Errorf("lock task: %w", err)
		}
		task = current
		if task.Status == status {
			return nil
		}

		task.Status = status
		task.Version++
		_, err = tx.Exec(ctx, `UPDATE tasks SET status = $2, version = $3 WHERE id = $1::text::uuid`,
			task.ID, task.Status, task.Version)
		if err != nil {
			return fmt.Errorf("update task: %w", err)
		}
		return appendEvent(ctx, tx, "TaskStatusChanged", task)
	})
	if err != nil {
		return models.Task{}, err
	}
	return task, nil
}
