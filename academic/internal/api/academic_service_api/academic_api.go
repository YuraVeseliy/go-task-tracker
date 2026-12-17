package academic_service_api

import (
	"context"
	"errors"

	"github.com/student/go-task-tracker/academic/internal/api"
	"github.com/student/go-task-tracker/academic/internal/models"
	academicpb "github.com/student/go-task-tracker/academic/internal/pb/academic_api"
	"github.com/student/go-task-tracker/academic/internal/validation"
	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type academicService interface {
	CreateCourse(ctx context.Context, teacherID, title string) (models.Course, error)
	ListCourses(ctx context.Context, studentID string) ([]models.Course, error)
	GetCourse(ctx context.Context, id string) (models.Course, error)
	EnrollStudent(ctx context.Context, courseID, studentID, teacherID string) error
	CreateLab(ctx context.Context, courseID, teacherID, title string) (models.Lab, error)
	ListLabs(ctx context.Context, courseID string) ([]models.Lab, error)
	GetLab(ctx context.Context, id string) (models.Lab, error)
	SubmitLab(ctx context.Context, labID, studentID string) (models.Work, error)
	GradeLab(ctx context.Context, labID, studentID, teacherID string, grade int32) (models.Work, error)
}

type AcademicServiceAPI struct {
	academicpb.UnimplementedAcademicServiceServer
	service academicService
	logger  *zap.Logger
}

func NewAcademicServiceAPI(service academicService, logger *zap.Logger) *AcademicServiceAPI {
	return &AcademicServiceAPI{service: service, logger: logger}
}

func (s *AcademicServiceAPI) rpcError(err error) error {
	switch {
	case errors.Is(err, validation.ErrInvalidInput):
		return status.Error(codes.InvalidArgument, err.Error())
	case errors.Is(err, models.ErrNotFound):
		return status.Error(codes.NotFound, err.Error())
	case errors.Is(err, models.ErrForbidden):
		return status.Error(codes.PermissionDenied, err.Error())
	case errors.Is(err, models.ErrNotSubmitted):
		return status.Error(codes.FailedPrecondition, err.Error())
	default:
		if _, ok := status.FromError(err); ok {
			return err
		}
		return api.InternalError(s.logger, err)
	}
}
