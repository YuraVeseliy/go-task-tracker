package task_service_api

import (
	"context"

	"github.com/student/go-task-tracker/task/internal/api"
	"github.com/student/go-task-tracker/task/internal/models"
	taskpb "github.com/student/go-task-tracker/task/internal/pb/task_api"
)

func (s *TaskServiceAPI) CreateTask(ctx context.Context, request *taskpb.CreateTaskRequest) (*taskpb.Task, error) {
	task, err := s.service.CreateTask(ctx, request.GetUserId(), request.GetTitle())
	if err != nil {
		return nil, s.rpcError(err)
	}
	api.MarkCreated(ctx)
	return taskMessage(task), nil
}

func (s *TaskServiceAPI) ListTasks(ctx context.Context, request *taskpb.ListTasksRequest) (*taskpb.ListTasksResponse, error) {
	tasks, err := s.service.ListTasks(ctx, request.GetUserId(), request.GetStatus())
	if err != nil {
		return nil, s.rpcError(err)
	}
	response := &taskpb.ListTasksResponse{Tasks: make([]*taskpb.Task, 0, len(tasks))}
	for _, task := range tasks {
		response.Tasks = append(response.Tasks, taskMessage(task))
	}
	return response, nil
}

func (s *TaskServiceAPI) GetTask(ctx context.Context, request *taskpb.GetTaskRequest) (*taskpb.Task, error) {
	task, err := s.service.GetTask(ctx, request.GetId())
	if err != nil {
		return nil, s.rpcError(err)
	}
	return taskMessage(task), nil
}

func (s *TaskServiceAPI) UpdateTaskStatus(ctx context.Context, request *taskpb.UpdateTaskStatusRequest) (*taskpb.Task, error) {
	task, err := s.service.UpdateTaskStatus(ctx, request.GetId(), request.GetStatus())
	if err != nil {
		return nil, s.rpcError(err)
	}
	return taskMessage(task), nil
}

func taskMessage(task models.Task) *taskpb.Task {
	return &taskpb.Task{
		Id: task.ID, UserId: task.UserID, Title: task.Title,
		Status: task.Status, Version: task.Version,
	}
}
