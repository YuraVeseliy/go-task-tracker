package processors

import (
	"context"

	"github.com/student/go-task-tracker/stats/internal/models"
)

type taskEventsService interface {
	HandleTaskEvent(context.Context, models.TaskEvent) error
}

type TaskEventsProcessor struct {
	service taskEventsService
}

func NewTaskEventsProcessor(service taskEventsService) *TaskEventsProcessor {
	return &TaskEventsProcessor{service: service}
}

func (p *TaskEventsProcessor) Validate(key string, event *models.TaskEvent) error {
	return event.Validate(key)
}

func (p *TaskEventsProcessor) Handle(ctx context.Context, event models.TaskEvent) error {
	return p.service.HandleTaskEvent(ctx, event)
}
