package models

import (
	"errors"
	events "github.com/student/go-task-tracker/internal/models"
)

var ErrInvalidUserID = errors.New("user ID must be a UUID")
var ErrNotStudent = errors.New("the profile is not a student")

type Profile struct {
	ID   string
	Name string
	Role string
}

type Counts struct {
	Total int64 `json:"total"`
	Done  int64 `json:"done"`
}

type UserStats struct {
	User    Profile
	Total   int64
	Done    int64
	Percent float64
}

type LabFilter struct {
	StudentID string
	CourseID  string
	LabID     string
}

type LabStats struct {
	Total        int64
	Submitted    int64
	Graded       int64
	AverageGrade *float64
	Works        []events.AcademicEvent
}
