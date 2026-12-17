package academicService

import (
	"context"

	"github.com/google/uuid"
	"github.com/student/go-task-tracker/academic/internal/models"
	"github.com/student/go-task-tracker/academic/internal/validation"
)

func (s *AcademicService) CreateCourse(ctx context.Context, teacherID, title string) (models.Course, error) {
	teacherID, err := validation.ParseID("teacher_id", teacherID)
	if err != nil {
		return models.Course{}, err
	}
	title, err = validation.RequiredText("title", title, 200)
	if err != nil {
		return models.Course{}, err
	}
	if err := s.requireRole(ctx, teacherID, "teacher"); err != nil {
		return models.Course{}, err
	}
	course := models.Course{ID: uuid.NewString(), TeacherID: teacherID, Title: title}
	return course, s.storage.AddCourse(ctx, course)
}

func (s *AcademicService) ListCourses(ctx context.Context, studentID string) ([]models.Course, error) {
	var filter *string
	if studentID != "" {
		id, err := validation.ParseID("student_id", studentID)
		if err != nil {
			return nil, err
		}
		filter = &id
	}
	return s.storage.ListCourses(ctx, filter)
}

func (s *AcademicService) GetCourse(ctx context.Context, id string) (models.Course, error) {
	id, err := validation.ParseID("id", id)
	if err != nil {
		return models.Course{}, err
	}
	return s.storage.GetCourse(ctx, id)
}

func (s *AcademicService) EnrollStudent(ctx context.Context, courseID, studentID, teacherID string) error {
	courseID, err := validation.ParseID("course_id", courseID)
	if err != nil {
		return err
	}
	studentID, err = validation.ParseID("student_id", studentID)
	if err != nil {
		return err
	}
	teacherID, err = validation.ParseID("teacher_id", teacherID)
	if err != nil {
		return err
	}
	if err := s.requireRole(ctx, studentID, "student"); err != nil {
		return err
	}
	return s.storage.EnrollStudent(ctx, courseID, studentID, teacherID)
}
