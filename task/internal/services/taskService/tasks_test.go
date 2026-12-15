package taskService

import (
	"errors"

	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
	"github.com/student/go-task-tracker/task/internal/models"
)

func (s *TaskServiceSuite) TestCreateTaskSetsInitialStatusAndVersion() {
	userID := uuid.NewString()
	s.storage.EXPECT().AddTask(s.ctx, mock.MatchedBy(func(task models.Task) bool {
		return uuid.Validate(task.ID) == nil && task.UserID == userID && task.Title == "Read Go" &&
			task.Status == models.StatusTodo && task.Version == 1
	})).Return(nil).Once()

	task, err := s.service.CreateTask(s.ctx, userID, " Read Go ")

	s.Require().NoError(err)
	s.Require().NoError(uuid.Validate(task.ID))
	s.Equal(models.Task{ID: task.ID, UserID: userID, Title: "Read Go", Status: models.StatusTodo, Version: 1}, task)
}

func (s *TaskServiceSuite) TestCreateTaskReturnsStorageError() {
	wantErr := errors.New("storage unavailable")
	userID := uuid.NewString()
	s.storage.EXPECT().AddTask(s.ctx, mock.MatchedBy(func(task models.Task) bool {
		return task.UserID == userID && task.Title == "Read Go"
	})).Return(wantErr).Once()

	task, err := s.service.CreateTask(s.ctx, userID, "Read Go")

	s.ErrorIs(err, wantErr)
	s.Empty(task)
}

func (s *TaskServiceSuite) TestListTasksFiltersByOwnerAndStatus() {
	userID := uuid.NewString()
	tasks := []models.Task{{ID: uuid.NewString(), UserID: userID, Status: models.StatusDone}}
	s.storage.EXPECT().GetUser(s.ctx, userID).Return(models.User{ID: userID}, nil).Once()
	s.storage.EXPECT().ListTasks(s.ctx, userID, models.StatusDone).Return(tasks, nil).Once()

	result, err := s.service.ListTasks(s.ctx, userID, models.StatusDone)

	s.Require().NoError(err)
	s.Equal(tasks, result)
}

func (s *TaskServiceSuite) TestListTasksRejectsUnknownOwner() {
	userID := uuid.NewString()
	s.storage.EXPECT().GetUser(s.ctx, userID).Return(models.User{}, models.ErrNotFound).Once()

	result, err := s.service.ListTasks(s.ctx, userID, "")

	s.ErrorIs(err, models.ErrNotFound)
	s.Nil(result)
}

func (s *TaskServiceSuite) TestGetTaskReturnsStorageResult() {
	task := models.Task{ID: uuid.NewString(), Title: "Read Go", Status: models.StatusTodo, Version: 1}
	s.storage.EXPECT().GetTask(s.ctx, task.ID).Return(task, nil).Once()

	result, err := s.service.GetTask(s.ctx, task.ID)

	s.Require().NoError(err)
	s.Equal(task, result)
}

func (s *TaskServiceSuite) TestUpdateTaskStatusReturnsStoredTask() {
	task := models.Task{ID: uuid.NewString(), Status: models.StatusDone, Version: 2}
	s.storage.EXPECT().UpdateTaskStatus(s.ctx, task.ID, models.StatusDone).Return(task, nil).Once()

	result, err := s.service.UpdateTaskStatus(s.ctx, task.ID, models.StatusDone)

	s.Require().NoError(err)
	s.Equal(task, result)
}

func (s *TaskServiceSuite) TestUpdateTaskStatusRejectsInvalidInput() {
	for _, test := range []struct {
		name, id, status string
	}{
		{"invalid ID", "invalid", models.StatusDone},
		{"unknown status", uuid.NewString(), "archived"},
	} {
		s.Run(test.name, func() {
			result, err := s.service.UpdateTaskStatus(s.ctx, test.id, test.status)
			s.ErrorIs(err, models.ErrInvalidInput)
			s.Empty(result)
		})
	}
}
