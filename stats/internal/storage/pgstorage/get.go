package pgstorage

import (
	"context"
	"fmt"

	events "github.com/student/go-task-tracker/internal/models"
	"github.com/student/go-task-tracker/stats/internal/models"
)

func (p *PGStorage) Counts(ctx context.Context, userID string) (models.Counts, error) {
	const query = `
		SELECT count(*), count(*) FILTER (WHERE status = 'done')
		FROM task_state
		WHERE user_id = $1::text::uuid`
	var counts models.Counts
	if err := p.pool.QueryRow(ctx, query, userID).Scan(&counts.Total, &counts.Done); err != nil {
		return models.Counts{}, fmt.Errorf("count user tasks: %w", err)
	}
	return counts, nil
}

func (p *PGStorage) ListLabWorks(ctx context.Context, filter models.LabFilter) ([]events.AcademicEvent, error) {
	rows, err := p.pool.Query(ctx, `
		SELECT id::text, course_id::text, lab_id::text, student_id::text, status, grade
		FROM lab_work_state
		WHERE ($1 = '' OR student_id = nullif($1, '')::uuid)
			AND ($2 = '' OR course_id = nullif($2, '')::uuid)
			AND ($3 = '' OR lab_id = nullif($3, '')::uuid)
		ORDER BY lab_id, student_id`, filter.StudentID, filter.CourseID, filter.LabID)
	if err != nil {
		return nil, fmt.Errorf("list lab work: %w", err)
	}
	defer rows.Close()

	var works []events.AcademicEvent
	for rows.Next() {
		var work events.AcademicEvent
		err := rows.Scan(&work.ID, &work.CourseID, &work.LabID, &work.StudentID, &work.Status, &work.Grade)
		if err != nil {
			return nil, fmt.Errorf("read lab work: %w", err)
		}
		works = append(works, work)
	}
	return works, rows.Err()
}
