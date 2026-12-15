package bootstrap

import (
	"github.com/student/go-task-tracker/stats/internal/services/processors"
	"github.com/student/go-task-tracker/stats/internal/services/statsService"
)

func InitProcessors(service *statsService.StatsService) (*processors.TaskEventsProcessor, *processors.AcademicEventsProcessor) {
	return processors.NewTaskEventsProcessor(service), processors.NewAcademicEventsProcessor(service)
}
