package processors

import (
	"context"
	"errors"

	"github.com/student/go-task-tracker/internal/models"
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
	if event.ID != key || event.Version < 1 {
		return errors.New("invalid work ID or version")
	}
	return nil
}

func (p *AcademicEventsProcessor) Handle(ctx context.Context, event models.AcademicEvent) error {
	return p.service.HandleAcademicEvent(ctx, event)
}
