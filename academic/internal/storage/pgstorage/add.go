package pgstorage

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/student/go-task-tracker/academic/internal/models"
)

func (p *PGStorage) AddCourse(ctx context.Context, course models.Course) error {
	_, err := p.pool.Exec(ctx, `INSERT INTO courses (id, teacher_id, title)
		VALUES ($1, $2, $3)`, course.ID, course.TeacherID, course.Title)
	return err
}

func (p *PGStorage) EnrollStudent(ctx context.Context, courseID, studentID, teacherID string) error {
	return pgx.BeginFunc(ctx, p.pool, func(tx pgx.Tx) error {
		if err := lockCourse(ctx, tx, courseID, teacherID); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `INSERT INTO enrollments (course_id, student_id)
			VALUES ($1::text::uuid, $2::text::uuid) ON CONFLICT DO NOTHING`, courseID, studentID)
		if err != nil {
			return err
		}
		return assignWorks(ctx, tx, courseID, nil, &studentID)
	})
}

func (p *PGStorage) AddLab(ctx context.Context, lab models.Lab, teacherID string) error {
	return pgx.BeginFunc(ctx, p.pool, func(tx pgx.Tx) error {
		if err := lockCourse(ctx, tx, lab.CourseID, teacherID); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `INSERT INTO labs (id, course_id, title)
			VALUES ($1::text::uuid, $2::text::uuid, $3)`, lab.ID, lab.CourseID, lab.Title)
		if err != nil {
			return err
		}
		return assignWorks(ctx, tx, lab.CourseID, &lab.ID, nil)
	})
}

func lockCourse(ctx context.Context, tx pgx.Tx, courseID, teacherID string) error {
	var ownerID string
	err := tx.QueryRow(ctx, `SELECT teacher_id::text FROM courses WHERE id = $1::text::uuid FOR UPDATE`, courseID).Scan(&ownerID)
	if err != nil {
		return rowError(err, "course")
	}
	if ownerID != teacherID {
		return models.ErrForbidden
	}
	return nil
}

func assignWorks(ctx context.Context, tx pgx.Tx, courseID string, labID, studentID *string) error {
	_, err := tx.Exec(ctx, `
		WITH assigned AS (
			INSERT INTO lab_works (course_id, lab_id, student_id)
			SELECT l.course_id, l.id, e.student_id
			FROM labs l JOIN enrollments e USING (course_id)
			WHERE l.course_id = $1::text::uuid
				AND ($2::text IS NULL OR l.id = $2::text::uuid)
				AND ($3::text IS NULL OR e.student_id = $3::text::uuid)
			ON CONFLICT (lab_id, student_id) DO NOTHING
			RETURNING *
		)
		INSERT INTO outbox (event_id, work_id, payload)
		SELECT gen_random_uuid(), id, to_jsonb(assigned) FROM assigned`, courseID, labID, studentID)
	return err
}
