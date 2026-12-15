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
		return nil, fmt.Errorf("init stats tables: %w", err)
	}
	return storage, nil
}

func (s *PGStorage) Close() {
	s.pool.Close()
}

func (s *PGStorage) initTables(ctx context.Context) error {
	const schema = `
CREATE TABLE IF NOT EXISTS task_state (
    task_id UUID PRIMARY KEY,
    user_id UUID NOT NULL,
    status TEXT NOT NULL CHECK (status IN ('todo', 'done')),
    version BIGINT NOT NULL CHECK (version >= 1)
);

CREATE INDEX IF NOT EXISTS task_state_user_id_idx ON task_state (user_id);

CREATE TABLE IF NOT EXISTS lab_work_state (
    id UUID PRIMARY KEY,
    course_id UUID NOT NULL,
    lab_id UUID NOT NULL,
    student_id UUID NOT NULL,
    status TEXT NOT NULL CHECK (status IN ('assigned', 'submitted', 'graded')),
    grade INTEGER CHECK (grade BETWEEN 2 AND 5),
    version BIGINT NOT NULL CHECK (version >= 1),
    CHECK ((status = 'graded') = (grade IS NOT NULL))
);

CREATE INDEX IF NOT EXISTS lab_work_state_course_idx ON lab_work_state (course_id);
CREATE INDEX IF NOT EXISTS lab_work_state_lab_idx ON lab_work_state (lab_id);
CREATE INDEX IF NOT EXISTS lab_work_state_student_idx ON lab_work_state (student_id);
`
	return postgres.InitSchema(ctx, s.pool, schema)
}
