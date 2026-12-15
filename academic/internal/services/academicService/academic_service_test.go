package academicService

import (
	"context"
	"testing"

	"github.com/stretchr/testify/suite"
	"github.com/student/go-task-tracker/academic/internal/services/academicService/mocks"
)

type AcademicServiceSuite struct {
	suite.Suite
	ctx      context.Context
	storage  *mocks.AcademicStorage
	profiles *mocks.ProfileClient
	service  *AcademicService
}

func (s *AcademicServiceSuite) SetupTest() {
	s.ctx = s.T().Context()
	s.storage = mocks.NewAcademicStorage(s.T())
	s.profiles = mocks.NewProfileClient(s.T())
	s.service = NewAcademicService(s.storage, s.profiles)
}

func TestAcademicServiceSuite(t *testing.T) {
	suite.Run(t, new(AcademicServiceSuite))
}
