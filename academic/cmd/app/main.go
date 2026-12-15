package main

import (
	"fmt"
	"os"

	"github.com/student/go-task-tracker/academic/config"
	"github.com/student/go-task-tracker/academic/internal/bootstrap"
)

func main() {
	cfg, err := config.LoadConfig(os.Getenv("configPath"))
	if err != nil {
		panic(fmt.Errorf("ошибка загрузки конфигурации: %w", err))
	}

	academicStorage := bootstrap.InitPGStorage(cfg)
	defer academicStorage.Close()
	academicApp := bootstrap.InitAcademicApp(cfg, academicStorage)
	bootstrap.AppRun(academicApp)
}
