package bootstrap

import (
	"github.com/student/go-task-tracker/stats/config"
	"github.com/student/go-task-tracker/stats/internal/api/stats_service_api"
	"github.com/student/go-task-tracker/stats/internal/storage/pgstorage"
	"github.com/student/go-task-tracker/stats/internal/storage/redisstorage"
)

func InitStatsApp(cfg config.Config, storage *pgstorage.PGStorage, cache *redisstorage.RedisCache) *App {
	logger := serviceLogger()
	taskClient := InitTaskClient(cfg)
	academicClient, err := InitAcademicClient(cfg)
	if err != nil {
		taskClient.Close()
		panic(err)
	}
	service := InitStatsService(storage, cache, taskClient, academicClient)
	taskProcessor, academicProcessor := InitProcessors(service)
	taskEvents, academicEvents := InitConsumers(cfg, taskProcessor, academicProcessor)
	return &App{
		cfg: cfg, api: stats_service_api.NewStatsServiceAPI(service, logger),
		taskEvents: taskEvents, academicEvents: academicEvents,
		closeClients: func() {
			academicClient.Close()
			taskClient.Close()
		},
	}
}
