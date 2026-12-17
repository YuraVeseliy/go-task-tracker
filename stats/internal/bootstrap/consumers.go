package bootstrap

import (
	"time"

	"github.com/segmentio/kafka-go"
	"github.com/student/go-task-tracker/stats/config"
	"github.com/student/go-task-tracker/stats/internal/consumer"
	"github.com/student/go-task-tracker/stats/internal/models"
	"github.com/student/go-task-tracker/stats/internal/services/processors"
)

func InitConsumers(
	cfg config.Config,
	taskProcessor *processors.TaskEventsProcessor,
	academicProcessor *processors.AcademicEventsProcessor,
) (*consumer.Consumer[models.TaskEvent], *consumer.Consumer[models.AcademicEvent]) {
	taskReader := newReader(cfg.Kafka.Brokers, cfg.Kafka.TaskTopic, "stats-service")
	academicReader := newReader(cfg.Kafka.Brokers, cfg.Kafka.AcademicTopic, "stats-service-academic")
	logger := serviceLogger()
	return consumer.NewTaskConsumer(taskReader, taskProcessor, logger),
		consumer.NewAcademicConsumer(academicReader, academicProcessor, logger)
}

func newReader(brokers []string, topic, groupID string) *kafka.Reader {
	return kafka.NewReader(kafka.ReaderConfig{
		Brokers: brokers, Topic: topic, GroupID: groupID,
		StartOffset: kafka.FirstOffset, CommitInterval: 0, MaxWait: time.Second,
	})
}
