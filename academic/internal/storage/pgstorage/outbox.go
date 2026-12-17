package pgstorage

import (
	outbox "github.com/student/go-task-tracker/internal/storage/pgstorage"
)

const workEventColumns = "id, course_id, lab_id, student_id, status, grade, version"

func (s *PGStorage) Outbox() *outbox.OutboxStorage {
	return outbox.NewOutboxStorage(s.pool, `
        SELECT event_id::text, work_id::text, payload->>'status', payload::text
        FROM outbox WHERE published_at IS NULL
        ORDER BY position LIMIT 1 FOR UPDATE`)
}
