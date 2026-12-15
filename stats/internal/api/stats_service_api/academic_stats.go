package stats_service_api

import (
	"context"

	events "github.com/student/go-task-tracker/internal/models"
	"github.com/student/go-task-tracker/stats/internal/models"
	academicpb "github.com/student/go-task-tracker/stats/internal/pb/academic_api"
	statspb "github.com/student/go-task-tracker/stats/internal/pb/stats_api"
)

func (s *StatsServiceAPI) GetStudentStats(ctx context.Context, req *statspb.GetUserStatsRequest) (*statspb.LabStats, error) {
	report, err := s.service.GetStudentStats(ctx, req.GetId())
	if err != nil {
		return nil, s.rpcError(err)
	}
	return labStatsMessage(report), nil
}

func (s *StatsServiceAPI) GetCourseStats(ctx context.Context, req *academicpb.GetCourseRequest) (*statspb.LabStats, error) {
	report, err := s.service.GetCourseStats(ctx, req.GetId())
	if err != nil {
		return nil, s.rpcError(err)
	}
	return labStatsMessage(report), nil
}

func (s *StatsServiceAPI) GetLabStats(ctx context.Context, req *academicpb.GetLabRequest) (*statspb.LabStats, error) {
	report, err := s.service.GetLabStats(ctx, req.GetId())
	if err != nil {
		return nil, s.rpcError(err)
	}
	return labStatsMessage(report), nil
}

func labStatsMessage(report models.LabStats) *statspb.LabStats {
	response := &statspb.LabStats{
		Total: report.Total, Submitted: report.Submitted,
		Graded: report.Graded, AverageGrade: report.AverageGrade,
	}
	for _, work := range report.Works {
		response.Works = append(response.Works, workMessage(work))
	}
	return response
}

func workMessage(work events.AcademicEvent) *academicpb.LabWork {
	return &academicpb.LabWork{
		Id: work.ID, CourseId: work.CourseID, LabId: work.LabID,
		StudentId: work.StudentID, Status: work.Status, Grade: work.Grade,
	}
}
