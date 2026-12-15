package bootstrap

import (
	"github.com/student/go-task-tracker/stats/internal/clients"
	"github.com/student/go-task-tracker/stats/internal/services/statsService"
	"github.com/student/go-task-tracker/stats/internal/storage/pgstorage"
	"github.com/student/go-task-tracker/stats/internal/storage/redisstorage"
)

func InitStatsService(storage *pgstorage.PGStorage, cache *redisstorage.RedisCache, taskClient *clients.TaskClient, academicClient *clients.AcademicClient) *statsService.StatsService {
	return statsService.NewStatsService(storage, cache, taskClient.GetProfile, academicClient, serviceLogger())
}
