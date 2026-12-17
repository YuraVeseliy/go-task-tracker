package bootstrap

import (
	"github.com/student/go-task-tracker/academic/config"
	"github.com/student/go-task-tracker/academic/internal/producer"
	"github.com/student/go-task-tracker/academic/internal/storage/pgstorage"
)

func InitAcademicPublisher(cfg config.Config, storage *pgstorage.PGStorage) *producer.OutboxPublisher {
	return producer.NewOutboxPublisher(storage.Outbox(), cfg.Kafka.Brokers, cfg.Kafka.AcademicTopic, "lab_work_published", "work_id", serviceLogger())
}
