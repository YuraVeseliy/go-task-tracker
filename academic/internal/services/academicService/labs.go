package academicService

import (
	"context"

	"github.com/google/uuid"
	"github.com/student/go-task-tracker/academic/internal/models"
	"github.com/student/go-task-tracker/academic/internal/validation"
)

func (s *AcademicService) CreateLab(ctx context.Context, courseID, teacherID, title string) (models.Lab, error) {
	courseID, err := validation.ParseID("course_id", courseID)
	if err != nil {
		return models.Lab{}, err
	}
	teacherID, err = validation.ParseID("teacher_id", teacherID)
	if err != nil {
		return models.Lab{}, err
	}
	title, err = validation.RequiredText("title", title, 200)
	if err != nil {
		return models.Lab{}, err
	}
	lab := models.Lab{ID: uuid.NewString(), CourseID: courseID, Title: title}
	return lab, s.storage.AddLab(ctx, lab, teacherID)
}

func (s *AcademicService) ListLabs(ctx context.Context, courseID string) ([]models.Lab, error) {
	course, err := s.GetCourse(ctx, courseID)
	if err != nil {
		return nil, err
	}
	return s.storage.ListLabs(ctx, course.ID)
}

func (s *AcademicService) GetLab(ctx context.Context, id string) (models.Lab, error) {
	id, err := validation.ParseID("id", id)
	if err != nil {
		return models.Lab{}, err
	}
	return s.storage.GetLab(ctx, id)
}

func (s *AcademicService) SubmitLab(ctx context.Context, labID, studentID string) (models.Work, error) {
	labID, err := validation.ParseID("lab_id", labID)
	if err != nil {
		return models.Work{}, err
	}
	studentID, err = validation.ParseID("student_id", studentID)
	if err != nil {
		return models.Work{}, err
	}
	return s.storage.ChangeWork(ctx, labID, studentID, "", nil)
}

func (s *AcademicService) GradeLab(ctx context.Context, labID, studentID, teacherID string, grade int32) (models.Work, error) {
	labID, err := validation.ParseID("lab_id", labID)
	if err != nil {
		return models.Work{}, err
	}
	studentID, err = validation.ParseID("student_id", studentID)
	if err != nil {
		return models.Work{}, err
	}
	teacherID, err = validation.ParseID("teacher_id", teacherID)
	if err != nil {
		return models.Work{}, err
	}
	if err := validateGrade(grade); err != nil {
		return models.Work{}, err
	}
	return s.storage.ChangeWork(ctx, labID, studentID, teacherID, &grade)
}
