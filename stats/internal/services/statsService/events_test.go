package statsService

import (
	"errors"

	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
	events "github.com/student/go-task-tracker/stats/internal/models"
)

func (s *StatsServiceSuite) TestHandleTaskEventInvalidatesCacheAfterStorage() {
	event := events.TaskEvent{
		EventID: uuid.NewString(), TaskID: uuid.NewString(), UserID: uuid.NewString(),
		Type: "TaskStatusChanged", Status: "done", Version: 2,
	}
	write := s.storage.EXPECT().ApplyTaskEvent(s.ctx, event).Return(nil).Once()
	invalidate := s.cache.EXPECT().DeleteCounts(s.ctx, event.UserID).Return(nil).Once()
	mock.InOrder(write, invalidate)

	err := s.service.HandleTaskEvent(s.ctx, event)

	s.NoError(err)
}

func (s *StatsServiceSuite) TestHandleTaskEventReturnsStorageErrorBeforeInvalidatingCache() {
	event := events.TaskEvent{TaskID: uuid.NewString(), UserID: uuid.NewString(), Version: 2}
	wantErr := errors.New("write failed")
	s.storage.EXPECT().ApplyTaskEvent(s.ctx, event).Return(wantErr).Once()

	err := s.service.HandleTaskEvent(s.ctx, event)

	s.ErrorIs(err, wantErr)
}

func (s *StatsServiceSuite) TestHandleAcademicEventReturnsStorageError() {
	event := events.AcademicEvent{ID: uuid.NewString(), Status: events.StatusSubmitted, Version: 2}
	wantErr := errors.New("write failed")
	s.storage.EXPECT().ApplyAcademicEvent(s.ctx, event).Return(wantErr).Once()

	err := s.service.HandleAcademicEvent(s.ctx, event)

	s.ErrorIs(err, wantErr)
}
