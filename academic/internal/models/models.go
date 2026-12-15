package models

import (
	"errors"
	events "github.com/student/go-task-tracker/internal/models"
)

const (
	StatusAssigned  = events.StatusAssigned
	StatusSubmitted = events.StatusSubmitted
	StatusGraded    = events.StatusGraded
)

var (
	ErrNotFound     = errors.New("not found")
	ErrForbidden    = errors.New("permission denied")
	ErrNotSubmitted = errors.New("the lab must be submitted before grading")
)

type Course struct {
	ID        string
	TeacherID string
	Title     string
}

type Lab struct {
	ID       string
	CourseID string
	Title    string
}

type Work = events.AcademicEvent
