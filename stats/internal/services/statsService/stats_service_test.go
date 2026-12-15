package statsService

import (
	"context"
	"testing"

	"github.com/stretchr/testify/suite"
	"github.com/student/go-task-tracker/stats/internal/models"
	"github.com/student/go-task-tracker/stats/internal/services/statsService/mocks"
	"go.uber.org/zap"
)

type StatsServiceSuite struct {
	suite.Suite
	ctx      context.Context
	storage  *mocks.StatsStorage
	cache    *mocks.StatsCache
	academic *mocks.AcademicClient
	lookup   ProfileLookup
	service  *StatsService
}

func (s *StatsServiceSuite) SetupTest() {
	s.ctx = s.T().Context()
	s.storage = mocks.NewStatsStorage(s.T())
	s.cache = mocks.NewStatsCache(s.T())
	s.academic = mocks.NewAcademicClient(s.T())
	s.lookup = func(ctx context.Context, id string) (models.Profile, error) {
		s.Require().Equal(s.ctx, ctx)
		return models.Profile{ID: id, Name: "Alex", Role: "student"}, nil
	}
	s.service = NewStatsService(s.storage, s.cache, func(ctx context.Context, id string) (models.Profile, error) {
		return s.lookup(ctx, id)
	}, s.academic, zap.NewNop())
}

func TestStatsServiceSuite(t *testing.T) {
	suite.Run(t, new(StatsServiceSuite))
}
