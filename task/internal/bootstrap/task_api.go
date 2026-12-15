package bootstrap

import (
	"github.com/student/go-task-tracker/task/config"
	"github.com/student/go-task-tracker/task/internal/api/task_service_api"
	"github.com/student/go-task-tracker/task/internal/services/taskService"
	"github.com/student/go-task-tracker/task/internal/storage/pgstorage"
)

func InitTaskApp(cfg config.Config, service *taskService.TaskService, storage *pgstorage.PGStorage) *App {
	return &App{cfg: cfg, api: task_service_api.NewTaskServiceAPI(service, serviceLogger()), storage: storage}
}
