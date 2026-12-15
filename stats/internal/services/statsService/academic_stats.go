package statsService

import (
	"context"

	events "github.com/student/go-task-tracker/internal/models"

	"github.com/student/go-task-tracker/internal/validation"
	"github.com/student/go-task-tracker/stats/internal/models"
)

func (s *StatsService) GetStudentStats(ctx context.Context, id string) (models.LabStats, error) {
	studentID, err := validation.ParseID("id", id)
	if err != nil {
		return models.LabStats{}, err
	}
	profile, err := s.lookup(ctx, studentID)
	if err != nil {
		return models.LabStats{}, err
	}
	if profile.Role != "student" {
		return models.LabStats{}, models.ErrNotStudent
	}
	return s.labReport(ctx, models.LabFilter{StudentID: studentID})
}

func (s *StatsService) GetCourseStats(ctx context.Context, id string) (models.LabStats, error) {
	courseID, err := s.academic.GetCourseID(ctx, id)
	if err != nil {
		return models.LabStats{}, err
	}
	return s.labReport(ctx, models.LabFilter{CourseID: courseID})
}

func (s *StatsService) GetLabStats(ctx context.Context, id string) (models.LabStats, error) {
	labID, err := s.academic.GetLabID(ctx, id)
	if err != nil {
		return models.LabStats{}, err
	}
	return s.labReport(ctx, models.LabFilter{LabID: labID})
}

func (s *StatsService) labReport(ctx context.Context, filter models.LabFilter) (models.LabStats, error) {
	works, err := s.storage.ListLabWorks(ctx, filter)
	if err != nil {
		return models.LabStats{}, err
	}
	report := models.LabStats{Works: works, Total: int64(len(works))}
	var gradeSum int64
	for _, work := range works {
		if work.Status != events.StatusAssigned {
			report.Submitted++
		}
		if work.Grade != nil {
			report.Graded++
			gradeSum += int64(*work.Grade)
		}
	}
	if report.Graded != 0 {
		averageGrade := float64(gradeSum) / float64(report.Graded)
		report.AverageGrade = &averageGrade
	}
	return report, nil
}
