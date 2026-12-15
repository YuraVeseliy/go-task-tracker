package pgstorage

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/student/go-task-tracker/academic/internal/models"
)

func (p *PGStorage) ChangeWork(ctx context.Context, labID, studentID, teacherID string, grade *int32) (models.Work, error) {
	var work models.Work
	err := pgx.BeginFunc(ctx, p.pool, func(tx pgx.Tx) error {
		var ownerID string
		err := tx.QueryRow(ctx, `
			SELECT w.id::text, w.course_id::text, w.lab_id::text, w.student_id::text,
			       w.status, w.grade, w.version, c.teacher_id::text
			FROM lab_works w JOIN courses c ON c.id = w.course_id
			WHERE w.lab_id = $1::text::uuid AND w.student_id = $2::text::uuid FOR UPDATE OF w`, labID, studentID).
			Scan(&work.ID, &work.CourseID, &work.LabID, &work.StudentID,
				&work.Status, &work.Grade, &work.Version, &ownerID)
		if err != nil {
			return rowError(err, "lab work")
		}

		if grade == nil {
			if work.Status != models.StatusAssigned {
				return nil
			}
			work.Status = models.StatusSubmitted
		} else {
			if teacherID != ownerID {
				return models.ErrForbidden
			}
			if work.Status == models.StatusAssigned {
				return models.ErrNotSubmitted
			}
			if work.Grade != nil && *work.Grade == *grade {
				return nil
			}
			work.Status = models.StatusGraded
			work.Grade = grade
		}
		work.Version++
		_, err = tx.Exec(ctx, `UPDATE lab_works SET status = $2, grade = $3, version = $4 WHERE id = $1::text::uuid`,
			work.ID, work.Status, work.Grade, work.Version)
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `INSERT INTO outbox (event_id, work_id, payload)
			SELECT gen_random_uuid(), id, to_jsonb(w) FROM lab_works w WHERE id = $1::text::uuid`, work.ID)
		return err
	})
	return work, err
}
