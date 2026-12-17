package consumer

import (
	"context"

	"github.com/segmentio/kafka-go"
	"github.com/student/go-task-tracker/stats/internal/models"
	"go.uber.org/zap"
)

type eventProcessor[Event any] interface {
	Validate(key string, event *Event) error
	Handle(context.Context, Event) error
}

type messageReader interface {
	FetchMessage(context.Context) (kafka.Message, error)
	CommitMessages(context.Context, ...kafka.Message) error
	Close() error
}

type Consumer[Event any] struct {
	reader    messageReader
	fields    func(Event) []zap.Field
	processor eventProcessor[Event]
	logger    *zap.Logger
	label     string
}

func NewTaskConsumer(reader *kafka.Reader, processor eventProcessor[models.TaskEvent], logger *zap.Logger) *Consumer[models.TaskEvent] {
	return &Consumer[models.TaskEvent]{reader: reader, fields: taskEventFields, processor: processor, logger: logger, label: "task_event"}
}

func NewAcademicConsumer(reader *kafka.Reader, processor eventProcessor[models.AcademicEvent], logger *zap.Logger) *Consumer[models.AcademicEvent] {
	return &Consumer[models.AcademicEvent]{reader: reader, fields: academicEventFields, processor: processor, logger: logger, label: "lab_work"}
}

func (c *Consumer[Event]) Close() error {
	return c.reader.Close()
}
