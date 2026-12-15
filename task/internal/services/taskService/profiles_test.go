package taskService

import (
	"strings"

	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
	"github.com/student/go-task-tracker/task/internal/models"
)

func (s *TaskServiceSuite) TestCreateUserDefaultsToStudent() {
	s.storage.EXPECT().CreateUser(s.ctx, mock.MatchedBy(func(user models.User) bool {
		return uuid.Validate(user.ID) == nil && user.Name == "Alex" && user.Role == models.RoleStudent
	})).Return(nil).Once()

	user, err := s.service.CreateUser(s.ctx, " Alex ", "")

	s.Require().NoError(err)
	s.Require().NoError(uuid.Validate(user.ID))
	s.Equal("Alex", user.Name)
	s.Equal(models.RoleStudent, user.Role)
}

func (s *TaskServiceSuite) TestCreateUserRejectsInvalidInput() {
	for _, test := range []struct {
		name, input, role string
	}{
		{"blank name", " ", models.RoleStudent},
		{"unknown role", "Alex", "admin"},
	} {
		s.Run(test.name, func() {
			user, err := s.service.CreateUser(s.ctx, test.input, test.role)
			s.ErrorIs(err, models.ErrInvalidInput)
			s.Empty(user)
		})
	}
}

func (s *TaskServiceSuite) TestListUsersReturnsStoredUsers() {
	users := []models.User{{ID: uuid.NewString(), Name: "Alex", Role: models.RoleStudent}}
	s.storage.EXPECT().ListUsers(s.ctx).Return(users, nil).Once()

	result, err := s.service.ListUsers(s.ctx)

	s.Require().NoError(err)
	s.Equal(users, result)
}

func (s *TaskServiceSuite) TestGetUserNormalizesID() {
	user := models.User{ID: uuid.NewString(), Name: "Alex", Role: models.RoleStudent}
	s.storage.EXPECT().GetUser(s.ctx, user.ID).Return(user, nil).Once()

	result, err := s.service.GetUser(s.ctx, strings.ToUpper(user.ID))

	s.Require().NoError(err)
	s.Equal(user, result)
}
