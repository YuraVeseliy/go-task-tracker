package statsService

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/student/go-task-tracker/stats/internal/models"
)

func (s *StatsServiceSuite) TestGetCourseStatsAveragesOnlyGradedWork() {
	courseID := uuid.NewString()
	four, five := int32(4), int32(5)
	works := []models.AcademicEvent{
		{Status: models.StatusAssigned},
		{Status: models.StatusSubmitted},
		{Status: models.StatusGraded, Grade: &four},
		{Status: models.StatusGraded, Grade: &five},
	}
	s.academic.EXPECT().GetCourseID(s.ctx, courseID).Return(courseID, nil).Once()
	s.storage.EXPECT().ListLabWorks(s.ctx, models.LabFilter{CourseID: courseID}).Return(works, nil).Once()

	result, err := s.service.GetCourseStats(s.ctx, courseID)

	s.Require().NoError(err)
	average := 4.5
	s.Equal(models.LabStats{Total: 4, Submitted: 3, Graded: 2, AverageGrade: &average, Works: works}, result)
}

func (s *StatsServiceSuite) TestGetLabStatsHasNoAverageUntilGraded() {
	labID := uuid.NewString()
	works := []models.AcademicEvent{{LabID: labID, Status: models.StatusSubmitted}}
	s.academic.EXPECT().GetLabID(s.ctx, labID).Return(labID, nil).Once()
	s.storage.EXPECT().ListLabWorks(s.ctx, models.LabFilter{LabID: labID}).Return(works, nil).Once()

	result, err := s.service.GetLabStats(s.ctx, labID)

	s.Require().NoError(err)
	s.Equal(models.LabStats{Total: 1, Submitted: 1, Works: works}, result)
}

func (s *StatsServiceSuite) TestGetStudentStatsRejectsTeacher() {
	teacherID := uuid.NewString()
	s.lookup = func(ctx context.Context, id string) (models.Profile, error) {
		s.Equal(s.ctx, ctx)
		s.Equal(teacherID, id)
		return models.Profile{ID: teacherID, Role: "teacher"}, nil
	}

	result, err := s.service.GetStudentStats(s.ctx, teacherID)

	s.ErrorIs(err, models.ErrNotStudent)
	s.Empty(result)
}

func (s *StatsServiceSuite) TestGetStudentStatsReturnsStorageError() {
	studentID := uuid.NewString()
	wantErr := errors.New("storage unavailable")
	s.storage.EXPECT().ListLabWorks(s.ctx, models.LabFilter{StudentID: studentID}).Return(nil, wantErr).Once()

	result, err := s.service.GetStudentStats(s.ctx, studentID)

	s.ErrorIs(err, wantErr)
	s.Empty(result)
}
