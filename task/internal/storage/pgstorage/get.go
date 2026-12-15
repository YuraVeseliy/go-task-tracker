package pgstorage

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/student/go-task-tracker/task/internal/models"
)

func (r *PGStorage) ListUsers(ctx context.Context) ([]models.User, error) {
	rows, err := r.pool.Query(ctx, `SELECT id::text, name, role FROM users ORDER BY created_at, id`)
	if err != nil {
		return nil, fmt.Errorf("list users: %w", err)
	}
	users, err := pgx.CollectRows(rows, pgx.RowToStructByPos[models.User])
	if err != nil {
		return nil, fmt.Errorf("list users: %w", err)
	}
	return users, nil
}

func (r *PGStorage) GetUser(ctx context.Context, id string) (models.User, error) {
	var user models.User
	err := r.pool.QueryRow(ctx, `SELECT id::text, name, role FROM users WHERE id = $1::text::uuid`, id).Scan(&user.ID, &user.Name, &user.Role)
	if errors.Is(err, pgx.ErrNoRows) {
		return models.User{}, fmt.Errorf("%w: user", models.ErrNotFound)
	}
	if err != nil {
		return models.User{}, fmt.Errorf("get user: %w", err)
	}
	return user, nil
}

func (r *PGStorage) ListTasks(ctx context.Context, userID, status string) ([]models.Task, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id::text, user_id::text, title, status, version FROM tasks
		WHERE user_id = $1::text::uuid AND ($2 = '' OR status = $2)
		ORDER BY created_at, id`, userID, status)
	if err != nil {
		return nil, fmt.Errorf("list tasks: %w", err)
	}
	tasks, err := pgx.CollectRows(rows, pgx.RowToStructByPos[models.Task])
	if err != nil {
		return nil, fmt.Errorf("list tasks: %w", err)
	}
	return tasks, nil
}

func (r *PGStorage) GetTask(ctx context.Context, id string) (models.Task, error) {
	task, err := scanTask(r.pool.QueryRow(ctx, `
		SELECT id::text, user_id::text, title, status, version FROM tasks WHERE id = $1::text::uuid`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return models.Task{}, fmt.Errorf("%w: task", models.ErrNotFound)
	}
	if err != nil {
		return models.Task{}, fmt.Errorf("get task: %w", err)
	}
	return task, nil
}

func scanTask(row pgx.Row) (models.Task, error) {
	var task models.Task
	err := row.Scan(&task.ID, &task.UserID, &task.Title, &task.Status, &task.Version)
	return task, err
}
