package academic_service_api

import (
	"context"

	"github.com/student/go-task-tracker/academic/internal/api"
	"github.com/student/go-task-tracker/academic/internal/models"
	academicpb "github.com/student/go-task-tracker/academic/internal/pb/academic_api"
)

func (s *AcademicServiceAPI) CreateCourse(ctx context.Context, req *academicpb.CreateCourseRequest) (*academicpb.Course, error) {
	course, err := s.service.CreateCourse(ctx, req.GetTeacherId(), req.GetTitle())
	if err != nil {
		return nil, s.rpcError(err)
	}
	api.MarkCreated(ctx)
	return courseMessage(course), nil
}

func (s *AcademicServiceAPI) ListCourses(ctx context.Context, req *academicpb.ListCoursesRequest) (*academicpb.ListCoursesResponse, error) {
	courses, err := s.service.ListCourses(ctx, req.GetStudentId())
	if err != nil {
		return nil, s.rpcError(err)
	}
	response := &academicpb.ListCoursesResponse{}
	for _, course := range courses {
		response.Courses = append(response.Courses, courseMessage(course))
	}
	return response, nil
}

func (s *AcademicServiceAPI) GetCourse(ctx context.Context, req *academicpb.GetCourseRequest) (*academicpb.Course, error) {
	course, err := s.service.GetCourse(ctx, req.GetId())
	if err != nil {
		return nil, s.rpcError(err)
	}
	return courseMessage(course), nil
}

func (s *AcademicServiceAPI) EnrollStudent(ctx context.Context, req *academicpb.EnrollStudentRequest) (*academicpb.Enrollment, error) {
	if err := s.service.EnrollStudent(ctx, req.GetCourseId(), req.GetStudentId(), req.GetTeacherId()); err != nil {
		return nil, s.rpcError(err)
	}
	return &academicpb.Enrollment{CourseId: req.GetCourseId(), StudentId: req.GetStudentId()}, nil
}

func courseMessage(course models.Course) *academicpb.Course {
	return &academicpb.Course{Id: course.ID, TeacherId: course.TeacherID, Title: course.Title}
}
