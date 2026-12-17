package bootstrap

import (
	"github.com/student/go-task-tracker/task/config"
	"github.com/student/go-task-tracker/task/internal/producer"
	"github.com/student/go-task-tracker/task/internal/storage/pgstorage"
)

func InitTaskPublisher(cfg config.Config, storage *pgstorage.PGStorage) *producer.OutboxPublisher {
	return producer.NewOutboxPublisher(storage.Outbox(), cfg.Kafka.Brokers, cfg.Kafka.TaskTopic, "task_event_published", "task_id", serviceLogger())
}
