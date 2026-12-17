package academic_service_api

import (
	"context"

	"github.com/student/go-task-tracker/academic/internal/api"
	"github.com/student/go-task-tracker/academic/internal/models"
	academicpb "github.com/student/go-task-tracker/academic/internal/pb/academic_api"
)

func (s *AcademicServiceAPI) CreateLab(ctx context.Context, req *academicpb.CreateLabRequest) (*academicpb.Lab, error) {
	lab, err := s.service.CreateLab(ctx, req.GetCourseId(), req.GetTeacherId(), req.GetTitle())
	if err != nil {
		return nil, s.rpcError(err)
	}
	api.MarkCreated(ctx)
	return labMessage(lab), nil
}

func (s *AcademicServiceAPI) ListLabs(ctx context.Context, req *academicpb.ListLabsRequest) (*academicpb.ListLabsResponse, error) {
	labs, err := s.service.ListLabs(ctx, req.GetCourseId())
	if err != nil {
		return nil, s.rpcError(err)
	}
	response := &academicpb.ListLabsResponse{}
	for _, lab := range labs {
		response.Labs = append(response.Labs, labMessage(lab))
	}
	return response, nil
}

func (s *AcademicServiceAPI) GetLab(ctx context.Context, req *academicpb.GetLabRequest) (*academicpb.Lab, error) {
	lab, err := s.service.GetLab(ctx, req.GetId())
	if err != nil {
		return nil, s.rpcError(err)
	}
	return labMessage(lab), nil
}

func (s *AcademicServiceAPI) SubmitLab(ctx context.Context, req *academicpb.SubmitLabRequest) (*academicpb.LabWork, error) {
	work, err := s.service.SubmitLab(ctx, req.GetLabId(), req.GetStudentId())
	if err != nil {
		return nil, s.rpcError(err)
	}
	return workMessage(work), nil
}

func (s *AcademicServiceAPI) GradeLab(ctx context.Context, req *academicpb.GradeLabRequest) (*academicpb.LabWork, error) {
	work, err := s.service.GradeLab(ctx, req.GetLabId(), req.GetStudentId(), req.GetTeacherId(), req.GetGrade())
	if err != nil {
		return nil, s.rpcError(err)
	}
	return workMessage(work), nil
}

func labMessage(lab models.Lab) *academicpb.Lab {
	return &academicpb.Lab{Id: lab.ID, CourseId: lab.CourseID, Title: lab.Title}
}

func workMessage(work models.Work) *academicpb.LabWork {
	return &academicpb.LabWork{
		Id: work.ID, CourseId: work.CourseID, LabId: work.LabID,
		StudentId: work.StudentID, Status: work.Status, Grade: work.Grade,
	}
}
