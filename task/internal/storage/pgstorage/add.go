package pgstorage

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/student/go-task-tracker/task/internal/models"
)

func (r *PGStorage) CreateUser(ctx context.Context, user models.User) error {
	_, err := r.pool.Exec(ctx, `INSERT INTO users (id, name, role) VALUES ($1::text::uuid, $2, $3)`, user.ID, user.Name, user.Role)
	if err != nil {
		return fmt.Errorf("insert user: %w", err)
	}
	return nil
}

func (r *PGStorage) AddTask(ctx context.Context, task models.Task) error {
	return pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		result, err := tx.Exec(ctx, `
			INSERT INTO tasks (id, user_id, title, status, version)
			SELECT $1::text::uuid, id, $3, $4, $5 FROM users WHERE id = $2::text::uuid`,
			task.ID, task.UserID, task.Title, task.Status, task.Version)
		if err != nil {
			return fmt.Errorf("insert task: %w", err)
		}
		if result.RowsAffected() == 0 {
			return fmt.Errorf("%w: user", models.ErrNotFound)
		}
		return appendEvent(ctx, tx, "TaskCreated", task)
	})
}
