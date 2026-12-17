package statsService

import (
	"context"

	events "github.com/student/go-task-tracker/stats/internal/models"
	"go.uber.org/zap"
)

func (s *StatsService) HandleTaskEvent(ctx context.Context, event events.TaskEvent) error {
	s.cacheMu.Lock()
	defer s.cacheMu.Unlock()

	if err := s.storage.ApplyTaskEvent(ctx, event); err != nil {
		return err
	}
	if err := s.cache.DeleteCounts(ctx, event.UserID); err != nil {
		s.log.Warn("stats_cache_invalidation_failed", zap.String("user_id", event.UserID), zap.Error(err))
	}
	return nil
}

func (s *StatsService) HandleAcademicEvent(ctx context.Context, event events.AcademicEvent) error {
	return s.storage.ApplyAcademicEvent(ctx, event)
}
