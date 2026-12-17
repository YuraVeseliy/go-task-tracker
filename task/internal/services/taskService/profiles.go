package taskService

import (
	"context"

	"github.com/google/uuid"
	"github.com/student/go-task-tracker/task/internal/models"
	"github.com/student/go-task-tracker/task/internal/validation"
)

func (s *TaskService) CreateUser(ctx context.Context, name, role string) (models.User, error) {
	name, err := validation.RequiredText("name", name, 100)
	if err != nil {
		return models.User{}, err
	}
	role, err = validateRole(role)
	if err != nil {
		return models.User{}, err
	}
	user := models.User{ID: uuid.NewString(), Name: name, Role: role}
	if err := s.storage.CreateUser(ctx, user); err != nil {
		return models.User{}, err
	}
	return user, nil
}

func (s *TaskService) ListUsers(ctx context.Context) ([]models.User, error) {
	return s.storage.ListUsers(ctx)
}

func (s *TaskService) GetUser(ctx context.Context, id string) (models.User, error) {
	id, err := validation.ParseID("id", id)
	if err != nil {
		return models.User{}, err
	}
	return s.storage.GetUser(ctx, id)
}
