package academicService

import (
	"context"

	"github.com/student/go-task-tracker/academic/internal/models"
)

type AcademicStorage interface {
	AddCourse(context.Context, models.Course) error
	ListCourses(context.Context, *string) ([]models.Course, error)
	GetCourse(context.Context, string) (models.Course, error)
	EnrollStudent(context.Context, string, string, string) error
	AddLab(context.Context, models.Lab, string) error
	ListLabs(context.Context, string) ([]models.Lab, error)
	GetLab(context.Context, string) (models.Lab, error)
	ChangeWork(context.Context, string, string, string, *int32) (models.Work, error)
}

type ProfileClient interface {
	GetUserRole(context.Context, string) (string, error)
}

type AcademicService struct {
	storage  AcademicStorage
	profiles ProfileClient
}

func NewAcademicService(storage AcademicStorage, profiles ProfileClient) *AcademicService {
	return &AcademicService{storage: storage, profiles: profiles}
}
