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
		return nil, fmt.Errorf("init academic tables: %w", err)
	}
	return storage, nil
}

func (s *PGStorage) Close() {
	s.pool.Close()
}

func (s *PGStorage) initTables(ctx context.Context) error {
	const schema = `
CREATE TABLE IF NOT EXISTS courses (
    id UUID PRIMARY KEY,
    teacher_id UUID NOT NULL,
    title TEXT NOT NULL CHECK (char_length(title) BETWEEN 1 AND 200)
);

CREATE TABLE IF NOT EXISTS enrollments (
    course_id UUID NOT NULL REFERENCES courses(id),
    student_id UUID NOT NULL,
    PRIMARY KEY (course_id, student_id)
);

CREATE INDEX IF NOT EXISTS enrollments_student_id_idx ON enrollments (student_id);

CREATE TABLE IF NOT EXISTS labs (
    id UUID PRIMARY KEY,
    course_id UUID NOT NULL REFERENCES courses(id),
    title TEXT NOT NULL CHECK (char_length(title) BETWEEN 1 AND 200),
    UNIQUE (course_id, id)
);

CREATE TABLE IF NOT EXISTS lab_works (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    course_id UUID NOT NULL,
    lab_id UUID NOT NULL,
    student_id UUID NOT NULL,
    status TEXT NOT NULL DEFAULT 'assigned' CHECK (status IN ('assigned', 'submitted', 'graded')),
    grade INTEGER CHECK (grade BETWEEN 2 AND 5),
    version BIGINT NOT NULL DEFAULT 1 CHECK (version >= 1),
    UNIQUE (lab_id, student_id),
    CHECK ((status = 'graded') = (grade IS NOT NULL)),
    FOREIGN KEY (course_id, lab_id) REFERENCES labs(course_id, id),
    FOREIGN KEY (course_id, student_id) REFERENCES enrollments(course_id, student_id)
);

CREATE TABLE IF NOT EXISTS outbox (
    position BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    event_id UUID NOT NULL UNIQUE,
    work_id UUID NOT NULL REFERENCES lab_works(id),
    payload JSONB NOT NULL,
    published_at TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS outbox_pending_idx ON outbox (position) WHERE published_at IS NULL;
`
	return postgres.InitSchema(ctx, s.pool, schema)
}
