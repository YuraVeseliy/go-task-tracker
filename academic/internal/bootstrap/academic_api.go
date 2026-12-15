package bootstrap

import (
	"github.com/student/go-task-tracker/academic/config"
	"github.com/student/go-task-tracker/academic/internal/api/academic_service_api"
	"github.com/student/go-task-tracker/academic/internal/storage/pgstorage"
)

func InitAcademicApp(cfg config.Config, storage *pgstorage.PGStorage) *App {
	logger := serviceLogger()
	taskClient := InitTaskClient(cfg)
	service := InitAcademicService(storage, taskClient)
	return &App{cfg: cfg, api: academic_service_api.NewAcademicServiceAPI(service, logger),
		storage: storage, closeClient: taskClient.Close}
}
