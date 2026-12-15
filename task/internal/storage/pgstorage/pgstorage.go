package pgstorage

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	postgres "github.com/student/go-task-tracker/internal/storage/pgstorage"
)

type PGStorage struct {
	pool *pgxpool.Pool
}

func NewPGStorage(ctx context.Context, databaseURL string) (*PGStorage, error) {
	pool, err := postgres.OpenPostgres(ctx, databaseURL)
	if err != nil {
		return nil, err
	}

	storage := &PGStorage{pool: pool}
	if err := storage.initTables(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("init task tables: %w", err)
	}
	return storage, nil
}

func (s *PGStorage) Close() {
	s.pool.Close()
}

func (s *PGStorage) initTables(ctx context.Context) error {
	const schema = `
CREATE TABLE IF NOT EXISTS users (
    id UUID PRIMARY KEY,
    name TEXT NOT NULL CHECK (char_length(name) BETWEEN 1 AND 100),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

ALTER TABLE users ADD COLUMN IF NOT EXISTS role TEXT NOT NULL DEFAULT 'student'
    CHECK (role IN ('student', 'teacher'));

CREATE TABLE IF NOT EXISTS tasks (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL REFERENCES users(id),
    title TEXT NOT NULL CHECK (char_length(title) BETWEEN 1 AND 200),
    status TEXT NOT NULL CHECK (status IN ('todo', 'done')),
    version BIGINT NOT NULL CHECK (version > 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS tasks_user_id_idx ON tasks (user_id);

CREATE TABLE IF NOT EXISTS outbox (
    position BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    event_id UUID NOT NULL UNIQUE,
    task_id UUID NOT NULL REFERENCES tasks(id),
    payload JSONB NOT NULL,
    published_at TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS outbox_pending_idx ON outbox (position) WHERE published_at IS NULL;
`
	return postgres.InitSchema(ctx, s.pool, schema)
}
