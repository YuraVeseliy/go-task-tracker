package main

import (
	"fmt"
	"os"

	"github.com/student/go-task-tracker/task/config"
	"github.com/student/go-task-tracker/task/internal/bootstrap"
)

func main() {
	cfg, err := config.LoadConfig(os.Getenv("configPath"))
	if err != nil {
		panic(fmt.Errorf("ошибка загрузки конфигурации: %w", err))
	}

	taskStorage := bootstrap.InitPGStorage(cfg)
	defer taskStorage.Close()
	taskService := bootstrap.InitTaskService(taskStorage)
	taskApp := bootstrap.InitTaskApp(cfg, taskService, taskStorage)
	bootstrap.AppRun(taskApp)
}
