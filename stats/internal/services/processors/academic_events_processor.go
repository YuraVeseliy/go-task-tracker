package processors

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/student/go-task-tracker/stats/internal/models"
)

type academicEventsService interface {
	HandleAcademicEvent(context.Context, models.AcademicEvent) error
}

type AcademicEventsProcessor struct {
	service academicEventsService
}

func NewAcademicEventsProcessor(service academicEventsService) *AcademicEventsProcessor {
	return &AcademicEventsProcessor{service: service}
}

func (p *AcademicEventsProcessor) Validate(key string, event *models.AcademicEvent) error {
	workID, err := uuid.Parse(event.ID)
	if err != nil || key != workID.String() {
		return errors.New("invalid work ID or Kafka key")
	}
	event.ID = workID.String()
	for _, field := range []struct {
		name string
		id   *string
	}{
		{"course_id", &event.CourseID},
		{"lab_id", &event.LabID},
		{"student_id", &event.StudentID},
	} {
		id, err := uuid.Parse(*field.id)
		if err != nil {
			return fmt.Errorf("invalid %s: %w", field.name, err)
		}
		*field.id = id.String()
	}
	if event.Version < 1 {
		return errors.New("work event version must be positive")
	}
	switch event.Status {
	case models.StatusAssigned, models.StatusSubmitted:
		if event.Grade != nil {
			return errors.New("ungraded work must not have a grade")
		}
	case models.StatusGraded:
		if event.Grade == nil || *event.Grade < 2 || *event.Grade > 5 {
			return errors.New("graded work must have a grade between 2 and 5")
		}
	default:
		return fmt.Errorf("invalid work status %q", event.Status)
	}
	return nil
}

func (p *AcademicEventsProcessor) Handle(ctx context.Context, event models.AcademicEvent) error {
	return p.service.HandleAcademicEvent(ctx, event)
}
