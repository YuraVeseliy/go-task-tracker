package models

import "errors"

const (
	StatusAssigned  = "assigned"
	StatusSubmitted = "submitted"
	StatusGraded    = "graded"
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

type Work struct {
	ID        string
	CourseID  string
	LabID     string
	StudentID string
	Status    string
	Grade     *int32
	Version   int64
}
