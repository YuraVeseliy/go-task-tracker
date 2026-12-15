package pgstorage

import (
	"context"
	"fmt"

	events "github.com/student/go-task-tracker/internal/models"
)

func (p *PGStorage) ApplyTaskEvent(ctx context.Context, event events.TaskEvent) error {
	const query = `
		INSERT INTO task_state (task_id, user_id, status, version)
		VALUES ($1::text::uuid, $2::text::uuid, $3, $4)
		ON CONFLICT (task_id) DO UPDATE SET
			status = EXCLUDED.status,
			version = EXCLUDED.version
		WHERE task_state.version < EXCLUDED.version`
	if _, err := p.pool.Exec(ctx, query, event.TaskID, event.UserID, event.Status, event.Version); err != nil {
		return fmt.Errorf("apply task event: %w", err)
	}
	return nil
}

func (p *PGStorage) ApplyAcademicEvent(ctx context.Context, work events.AcademicEvent) error {
	_, err := p.pool.Exec(ctx, `
		INSERT INTO lab_work_state (id, course_id, lab_id, student_id, status, grade, version)
		VALUES ($1::text::uuid, $2::text::uuid, $3::text::uuid, $4::text::uuid, $5, $6, $7)
		ON CONFLICT (id) DO UPDATE SET
			status = EXCLUDED.status, grade = EXCLUDED.grade, version = EXCLUDED.version
		WHERE lab_work_state.version < EXCLUDED.version`,
		work.ID, work.CourseID, work.LabID, work.StudentID, work.Status, work.Grade, work.Version)
	return err
}
