package taskService

import (
	"context"

	"github.com/student/go-task-tracker/task/internal/models"
)

type TaskStorage interface {
	CreateUser(ctx context.Context, user models.User) error
	ListUsers(ctx context.Context) ([]models.User, error)
	GetUser(ctx context.Context, id string) (models.User, error)
	AddTask(ctx context.Context, task models.Task) error
	ListTasks(ctx context.Context, userID, status string) ([]models.Task, error)
	GetTask(ctx context.Context, id string) (models.Task, error)
	UpdateTaskStatus(ctx context.Context, id, status string) (models.Task, error)
}

type TaskService struct {
	storage TaskStorage
}

func NewTaskService(storage TaskStorage) *TaskService {
	return &TaskService{storage: storage}
}
