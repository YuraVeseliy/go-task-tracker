package pgstorage

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/student/go-task-tracker/academic/internal/models"
)

func (p *PGStorage) ListCourses(ctx context.Context, studentID *string) ([]models.Course, error) {
	rows, err := p.pool.Query(ctx, `
		SELECT id::text, teacher_id::text, title FROM courses c
		WHERE $1::text IS NULL OR EXISTS (
			SELECT FROM enrollments WHERE course_id = c.id AND student_id = $1::text::uuid
		)
		ORDER BY title, id`, studentID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[models.Course])
}

func (p *PGStorage) GetCourse(ctx context.Context, id string) (models.Course, error) {
	var course models.Course
	err := p.pool.QueryRow(ctx, `SELECT id::text, teacher_id::text, title FROM courses WHERE id = $1::text::uuid`, id).
		Scan(&course.ID, &course.TeacherID, &course.Title)
	return course, rowError(err, "course")
}

func (p *PGStorage) ListLabs(ctx context.Context, courseID string) ([]models.Lab, error) {
	rows, err := p.pool.Query(ctx, `SELECT id::text, course_id::text, title FROM labs
		WHERE course_id = $1::text::uuid ORDER BY title, id`, courseID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[models.Lab])
}

func (p *PGStorage) GetLab(ctx context.Context, id string) (models.Lab, error) {
	var lab models.Lab
	err := p.pool.QueryRow(ctx, `SELECT id::text, course_id::text, title FROM labs WHERE id = $1::text::uuid`, id).
		Scan(&lab.ID, &lab.CourseID, &lab.Title)
	return lab, rowError(err, "lab")
}

func rowError(err error, entity string) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("%w: %s", models.ErrNotFound, entity)
	}
	return err
}
