package academicService

import (
	"errors"
	"strings"

	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
	"github.com/student/go-task-tracker/academic/internal/models"
)

func (s *AcademicServiceSuite) TestCreateCourseChecksTeacherAndSavesCourse() {
	teacherID := uuid.NewString()
	s.profiles.EXPECT().GetUserRole(s.ctx, teacherID).Return("teacher", nil).Once()
	s.storage.EXPECT().AddCourse(s.ctx, mock.MatchedBy(func(course models.Course) bool {
		return uuid.Validate(course.ID) == nil && course.TeacherID == teacherID && course.Title == "Go"
	})).Return(nil).Once()

	course, err := s.service.CreateCourse(s.ctx, strings.ToUpper(teacherID), " Go ")

	s.Require().NoError(err)
	s.Require().NoError(uuid.Validate(course.ID))
	s.Equal(models.Course{ID: course.ID, TeacherID: teacherID, Title: "Go"}, course)
}

func (s *AcademicServiceSuite) TestCreateCourseRejectsStudent() {
	studentID := uuid.NewString()
	s.profiles.EXPECT().GetUserRole(s.ctx, studentID).Return("student", nil).Once()

	course, err := s.service.CreateCourse(s.ctx, studentID, "Go")

	s.ErrorIs(err, models.ErrForbidden)
	s.Empty(course)
}

func (s *AcademicServiceSuite) TestCreateCourseReturnsProfileClientError() {
	wantErr := errors.New("profile service unavailable")
	teacherID := uuid.NewString()
	s.profiles.EXPECT().GetUserRole(s.ctx, teacherID).Return("", wantErr).Once()

	course, err := s.service.CreateCourse(s.ctx, teacherID, "Go")

	s.ErrorIs(err, wantErr)
	s.Empty(course)
}

func (s *AcademicServiceSuite) TestListCoursesPassesStudentFilter() {
	studentID := uuid.NewString()
	courses := []models.Course{{ID: uuid.NewString(), Title: "Go"}}
	s.storage.EXPECT().ListCourses(s.ctx, &studentID).Return(courses, nil).Once()

	result, err := s.service.ListCourses(s.ctx, strings.ToUpper(studentID))

	s.Require().NoError(err)
	s.Equal(courses, result)
}

func (s *AcademicServiceSuite) TestEnrollStudentChecksRoleAndPassesIDsToStorage() {
	courseID, studentID, teacherID := uuid.NewString(), uuid.NewString(), uuid.NewString()
	s.profiles.EXPECT().GetUserRole(s.ctx, studentID).Return("student", nil).Once()
	s.storage.EXPECT().EnrollStudent(s.ctx, courseID, studentID, teacherID).Return(nil).Once()

	err := s.service.EnrollStudent(s.ctx, courseID, studentID, teacherID)

	s.NoError(err)
}
