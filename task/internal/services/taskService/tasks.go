package taskService

import (
	"context"

	"github.com/google/uuid"
	"github.com/student/go-task-tracker/task/internal/models"
	"github.com/student/go-task-tracker/task/internal/validation"
)

func (s *TaskService) CreateTask(ctx context.Context, userID, title string) (models.Task, error) {
	userID, err := validation.ParseID("user_id", userID)
	if err != nil {
		return models.Task{}, err
	}
	title, err = validation.RequiredText("title", title, 200)
	if err != nil {
		return models.Task{}, err
	}
	task := models.Task{ID: uuid.NewString(), UserID: userID, Title: title, Status: models.StatusTodo, Version: 1}
	if err := s.storage.AddTask(ctx, task); err != nil {
		return models.Task{}, err
	}
	return task, nil
}

func (s *TaskService) ListTasks(ctx context.Context, userID, status string) ([]models.Task, error) {
	userID, err := validation.ParseID("user_id", userID)
	if err != nil {
		return nil, err
	}
	if status != "" {
		if err := validateStatus(status); err != nil {
			return nil, err
		}
	}
	if _, err := s.storage.GetUser(ctx, userID); err != nil {
		return nil, err
	}
	return s.storage.ListTasks(ctx, userID, status)
}

func (s *TaskService) GetTask(ctx context.Context, id string) (models.Task, error) {
	id, err := validation.ParseID("id", id)
	if err != nil {
		return models.Task{}, err
	}
	return s.storage.GetTask(ctx, id)
}

func (s *TaskService) UpdateTaskStatus(ctx context.Context, id, status string) (models.Task, error) {
	id, err := validation.ParseID("id", id)
	if err != nil {
		return models.Task{}, err
	}
	if err := validateStatus(status); err != nil {
		return models.Task{}, err
	}
	return s.storage.UpdateTaskStatus(ctx, id, status)
}
