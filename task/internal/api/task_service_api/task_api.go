package task_service_api

import (
	"context"
	"errors"

	"github.com/student/go-task-tracker/task/internal/api"
	"github.com/student/go-task-tracker/task/internal/models"
	taskpb "github.com/student/go-task-tracker/task/internal/pb/task_api"
	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type taskService interface {
	CreateUser(ctx context.Context, name, role string) (models.User, error)
	ListUsers(ctx context.Context) ([]models.User, error)
	GetUser(ctx context.Context, id string) (models.User, error)
	CreateTask(ctx context.Context, userID, title string) (models.Task, error)
	ListTasks(ctx context.Context, userID, status string) ([]models.Task, error)
	GetTask(ctx context.Context, id string) (models.Task, error)
	UpdateTaskStatus(ctx context.Context, id, status string) (models.Task, error)
}

type TaskServiceAPI struct {
	taskpb.UnimplementedTaskServiceServer
	service taskService
	logger  *zap.Logger
}

func NewTaskServiceAPI(service taskService, logger *zap.Logger) *TaskServiceAPI {
	return &TaskServiceAPI{service: service, logger: logger}
}

func (s *TaskServiceAPI) rpcError(err error) error {
	switch {
	case errors.Is(err, models.ErrInvalidInput):
		return status.Error(codes.InvalidArgument, err.Error())
	case errors.Is(err, models.ErrNotFound):
		return status.Error(codes.NotFound, err.Error())
	default:
		return api.InternalError(s.logger, err)
	}
}
