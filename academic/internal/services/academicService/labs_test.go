package academicService

import (
	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
	"github.com/student/go-task-tracker/academic/internal/models"
	"github.com/student/go-task-tracker/academic/internal/validation"
)

func (s *AcademicServiceSuite) TestCreateLabPassesTeacherAndLabToStorage() {
	courseID, teacherID := uuid.NewString(), uuid.NewString()
	s.storage.EXPECT().AddLab(s.ctx, mock.MatchedBy(func(lab models.Lab) bool {
		return uuid.Validate(lab.ID) == nil && lab.CourseID == courseID && lab.Title == "Channels"
	}), teacherID).Return(nil).Once()

	lab, err := s.service.CreateLab(s.ctx, courseID, teacherID, " Channels ")

	s.Require().NoError(err)
	s.Require().NoError(uuid.Validate(lab.ID))
	s.Equal(models.Lab{ID: lab.ID, CourseID: courseID, Title: "Channels"}, lab)
}

func (s *AcademicServiceSuite) TestListLabsReturnsLabsForExistingCourse() {
	course := models.Course{ID: uuid.NewString()}
	labs := []models.Lab{{ID: uuid.NewString(), CourseID: course.ID, Title: "Channels"}}
	s.storage.EXPECT().GetCourse(s.ctx, course.ID).Return(course, nil).Once()
	s.storage.EXPECT().ListLabs(s.ctx, course.ID).Return(labs, nil).Once()

	result, err := s.service.ListLabs(s.ctx, course.ID)

	s.Require().NoError(err)
	s.Equal(labs, result)
}

func (s *AcademicServiceSuite) TestListLabsRejectsMissingCourse() {
	courseID := uuid.NewString()
	s.storage.EXPECT().GetCourse(s.ctx, courseID).Return(models.Course{}, models.ErrNotFound).Once()

	result, err := s.service.ListLabs(s.ctx, courseID)

	s.ErrorIs(err, models.ErrNotFound)
	s.Nil(result)
}

func (s *AcademicServiceSuite) TestGetLabReturnsStorageResult() {
	lab := models.Lab{ID: uuid.NewString(), CourseID: uuid.NewString(), Title: "Channels"}
	s.storage.EXPECT().GetLab(s.ctx, lab.ID).Return(lab, nil).Once()

	result, err := s.service.GetLab(s.ctx, lab.ID)

	s.Require().NoError(err)
	s.Equal(lab, result)
}

func (s *AcademicServiceSuite) TestSubmitLabChangesWorkWithoutGrade() {
	work := models.Work{LabID: uuid.NewString(), StudentID: uuid.NewString(), Status: models.StatusSubmitted}
	s.storage.EXPECT().ChangeWork(s.ctx, work.LabID, work.StudentID, "", (*int32)(nil)).Return(work, nil).Once()

	result, err := s.service.SubmitLab(s.ctx, work.LabID, work.StudentID)

	s.Require().NoError(err)
	s.Equal(work, result)
}

func (s *AcademicServiceSuite) TestGradeLabPassesGradeAndTeacher() {
	teacherID, grade := uuid.NewString(), int32(5)
	work := models.Work{LabID: uuid.NewString(), StudentID: uuid.NewString(), Status: models.StatusGraded, Grade: &grade}
	s.storage.EXPECT().ChangeWork(s.ctx, work.LabID, work.StudentID, teacherID, &grade).Return(work, nil).Once()

	result, err := s.service.GradeLab(s.ctx, work.LabID, work.StudentID, teacherID, grade)

	s.Require().NoError(err)
	s.Equal(work, result)
}

func (s *AcademicServiceSuite) TestGradeLabRejectsOutOfRangeGrades() {
	labID, studentID, teacherID := uuid.NewString(), uuid.NewString(), uuid.NewString()
	for _, grade := range []int32{1, 6} {
		result, err := s.service.GradeLab(s.ctx, labID, studentID, teacherID, grade)

		s.ErrorIs(err, validation.ErrInvalidInput, "grade %d", grade)
		s.Empty(result)
	}
}

func (s *AcademicServiceSuite) TestGradeLabReturnsErrorForUnsubmittedWork() {
	labID, studentID, teacherID, grade := uuid.NewString(), uuid.NewString(), uuid.NewString(), int32(4)
	s.storage.EXPECT().ChangeWork(s.ctx, labID, studentID, teacherID, &grade).Return(models.Work{}, models.ErrNotSubmitted).Once()

	result, err := s.service.GradeLab(s.ctx, labID, studentID, teacherID, grade)

	s.ErrorIs(err, models.ErrNotSubmitted)
	s.Empty(result)
}
