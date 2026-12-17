package stats_service_api

import (
	"context"
	"errors"

	"github.com/student/go-task-tracker/stats/internal/api"
	"github.com/student/go-task-tracker/stats/internal/models"
	statspb "github.com/student/go-task-tracker/stats/internal/pb/stats_api"
	"github.com/student/go-task-tracker/stats/internal/validation"
	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type statsService interface {
	GetUserStats(context.Context, string) (models.UserStats, error)
	GetStudentStats(context.Context, string) (models.LabStats, error)
	GetCourseStats(context.Context, string) (models.LabStats, error)
	GetLabStats(context.Context, string) (models.LabStats, error)
}

type StatsServiceAPI struct {
	statspb.UnimplementedStatsServiceServer
	service statsService
	logger  *zap.Logger
}

func NewStatsServiceAPI(service statsService, logger *zap.Logger) *StatsServiceAPI {
	return &StatsServiceAPI{service: service, logger: logger}
}

func (s *StatsServiceAPI) rpcError(err error) error {
	switch {
	case errors.Is(err, models.ErrInvalidUserID), errors.Is(err, validation.ErrInvalidInput):
		return status.Error(codes.InvalidArgument, err.Error())
	case errors.Is(err, models.ErrNotStudent):
		return status.Error(codes.FailedPrecondition, err.Error())
	default:
		if _, ok := status.FromError(err); ok {
			return err
		}
		return api.InternalError(s.logger, err)
	}
}
