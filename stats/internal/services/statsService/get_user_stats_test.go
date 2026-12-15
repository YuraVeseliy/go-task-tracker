package statsService

import (
	"errors"
	"strings"

	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
	"github.com/student/go-task-tracker/stats/internal/models"
)

func (s *StatsServiceSuite) TestGetUserStatsFromCache() {
	userID := uuid.NewString()
	counts := models.Counts{Total: 3, Done: 1}
	s.cache.EXPECT().GetCounts(s.ctx, userID).Return(counts, true, nil).Once()

	result, err := s.service.GetUserStats(s.ctx, strings.ToUpper(userID))

	s.Require().NoError(err)
	s.Equal(models.UserStats{
		User:  models.Profile{ID: userID, Name: "Alex", Role: "student"},
		Total: 3, Done: 1, Percent: 33.3,
	}, result)
}

func (s *StatsServiceSuite) TestGetUserStatsFillsEmptyCache() {
	userID := uuid.NewString()
	counts := models.Counts{Total: 2, Done: 1}
	read := s.cache.EXPECT().GetCounts(s.ctx, userID).Return(models.Counts{}, false, nil).Once()
	query := s.storage.EXPECT().Counts(s.ctx, userID).Return(counts, nil).Once()
	write := s.cache.EXPECT().SetCounts(s.ctx, userID, counts).Return(nil).Once()
	mock.InOrder(read, query, write)

	result, err := s.service.GetUserStats(s.ctx, userID)

	s.Require().NoError(err)
	s.Equal(int64(2), result.Total)
	s.Equal(int64(1), result.Done)
	s.Equal(50.0, result.Percent)
}

func (s *StatsServiceSuite) TestGetUserStatsFallsBackWhenCacheIsUnavailable() {
	userID := uuid.NewString()
	cacheErr := errors.New("cache unavailable")
	s.cache.EXPECT().GetCounts(s.ctx, userID).Return(models.Counts{}, false, cacheErr).Once()
	s.storage.EXPECT().Counts(s.ctx, userID).Return(models.Counts{}, nil).Once()
	s.cache.EXPECT().SetCounts(s.ctx, userID, models.Counts{}).Return(cacheErr).Once()

	result, err := s.service.GetUserStats(s.ctx, userID)

	s.Require().NoError(err)
	s.Zero(result.Total)
	s.Zero(result.Done)
	s.Equal(0.0, result.Percent)
}

func (s *StatsServiceSuite) TestGetUserStatsReturnsStorageError() {
	userID := uuid.NewString()
	wantErr := errors.New("storage unavailable")
	s.cache.EXPECT().GetCounts(s.ctx, userID).Return(models.Counts{}, false, nil).Once()
	s.storage.EXPECT().Counts(s.ctx, userID).Return(models.Counts{}, wantErr).Once()

	result, err := s.service.GetUserStats(s.ctx, userID)

	s.ErrorIs(err, wantErr)
	s.Empty(result)
}

func (s *StatsServiceSuite) TestGetUserStatsRejectsInvalidID() {
	result, err := s.service.GetUserStats(s.ctx, "invalid")

	s.ErrorIs(err, models.ErrInvalidUserID)
	s.Empty(result)
}
