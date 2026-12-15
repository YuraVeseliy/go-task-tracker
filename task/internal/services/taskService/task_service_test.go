package taskService

import (
	"context"
	"testing"

	"github.com/stretchr/testify/suite"
	"github.com/student/go-task-tracker/task/internal/services/taskService/mocks"
)

type TaskServiceSuite struct {
	suite.Suite
	ctx     context.Context
	storage *mocks.TaskStorage
	service *TaskService
}

func (s *TaskServiceSuite) SetupTest() {
	s.ctx = s.T().Context()
	s.storage = mocks.NewTaskStorage(s.T())
	s.service = NewTaskService(s.storage)
}

func TestTaskServiceSuite(t *testing.T) {
	suite.Run(t, new(TaskServiceSuite))
}
