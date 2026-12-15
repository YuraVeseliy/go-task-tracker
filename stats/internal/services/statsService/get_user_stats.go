package statsService

import (
	"context"
	"math"

	"github.com/google/uuid"
	"github.com/student/go-task-tracker/stats/internal/models"
	"go.uber.org/zap"
)

func (s *StatsService) GetUserStats(ctx context.Context, userID string) (models.UserStats, error) {
	id, err := uuid.Parse(userID)
	if err != nil {
		return models.UserStats{}, models.ErrInvalidUserID
	}
	userID = id.String()
	profile, err := s.lookup(ctx, userID)
	if err != nil {
		return models.UserStats{}, err
	}
	s.cacheMu.RLock()
	defer s.cacheMu.RUnlock()
	counts, found, err := s.cache.GetCounts(ctx, userID)
	if err != nil {
		s.log.Warn("stats_cache_read_failed", zap.String("user_id", userID), zap.Error(err))
	}
	if !found {
		counts, err = s.storage.Counts(ctx, userID)
		if err != nil {
			return models.UserStats{}, err
		}
		if err := s.cache.SetCounts(ctx, userID, counts); err != nil {
			s.log.Warn("stats_cache_write_failed", zap.String("user_id", userID), zap.Error(err))
		}
	}
	s.log.Debug("stats_read", zap.String("user_id", userID), zap.Bool("cache_hit", found))
	var percent float64
	if counts.Total > 0 {
		percent = math.Round(1000*float64(counts.Done)/float64(counts.Total)) / 10
	}
	return models.UserStats{User: profile, Total: counts.Total, Done: counts.Done, Percent: percent}, nil
}
