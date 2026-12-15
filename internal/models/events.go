package models

import (
	"errors"
	"fmt"

	"github.com/google/uuid"
)

const (
	StatusAssigned  = "assigned"
	StatusSubmitted = "submitted"
	StatusGraded    = "graded"
)

type TaskEvent struct {
	EventID string `json:"event_id"`
	Type    string `json:"type"`
	TaskID  string `json:"task_id"`
	UserID  string `json:"user_id"`
	Status  string `json:"status"`
	Version int64  `json:"version"`
}

func (e *TaskEvent) Validate(key string) error {
	if _, err := uuid.Parse(e.EventID); err != nil {
		return fmt.Errorf("invalid event ID: %w", err)
	}
	taskID, err := uuid.Parse(e.TaskID)
	if err != nil {
		return fmt.Errorf("invalid task ID: %w", err)
	}
	userID, err := uuid.Parse(e.UserID)
	if err != nil {
		return fmt.Errorf("invalid user ID: %w", err)
	}
	if key != taskID.String() {
		return errors.New("Kafka message key must match task ID")
	}
	if e.Type != "TaskCreated" && e.Type != "TaskStatusChanged" {
		return fmt.Errorf("unknown task event type %q", e.Type)
	}
	if e.Status != "todo" && e.Status != "done" {
		return fmt.Errorf("invalid task status %q", e.Status)
	}
	if e.Version < 1 {
		return errors.New("task event version must be positive")
	}
	e.TaskID = taskID.String()
	e.UserID = userID.String()
	return nil
}

type AcademicEvent struct {
	ID        string `json:"id"`
	CourseID  string `json:"course_id"`
	LabID     string `json:"lab_id"`
	StudentID string `json:"student_id"`
	Status    string `json:"status"`
	Grade     *int32 `json:"grade"`
	Version   int64  `json:"version"`
}

type OutboxMessage struct {
	ID      string
	Key     string
	Type    string
	Payload string
}
