package task_service_api

import (
	"context"

	"github.com/student/go-task-tracker/task/internal/api"
	"github.com/student/go-task-tracker/task/internal/models"
	taskpb "github.com/student/go-task-tracker/task/internal/pb/task_api"
)

func (s *TaskServiceAPI) CreateUser(ctx context.Context, request *taskpb.CreateUserRequest) (*taskpb.User, error) {
	user, err := s.service.CreateUser(ctx, request.GetName(), request.GetRole())
	if err != nil {
		return nil, s.rpcError(err)
	}
	api.MarkCreated(ctx)
	return userMessage(user), nil
}

func (s *TaskServiceAPI) ListUsers(ctx context.Context, _ *taskpb.ListUsersRequest) (*taskpb.ListUsersResponse, error) {
	users, err := s.service.ListUsers(ctx)
	if err != nil {
		return nil, s.rpcError(err)
	}
	response := &taskpb.ListUsersResponse{Users: make([]*taskpb.User, 0, len(users))}
	for _, user := range users {
		response.Users = append(response.Users, userMessage(user))
	}
	return response, nil
}

func (s *TaskServiceAPI) GetUser(ctx context.Context, request *taskpb.GetUserRequest) (*taskpb.User, error) {
	user, err := s.service.GetUser(ctx, request.GetId())
	if err != nil {
		return nil, s.rpcError(err)
	}
	return userMessage(user), nil
}

func userMessage(user models.User) *taskpb.User {
	return &taskpb.User{Id: user.ID, Name: user.Name, Role: user.Role}
}
