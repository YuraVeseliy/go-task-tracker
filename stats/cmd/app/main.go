package main

import (
	"fmt"
	"os"

	"github.com/student/go-task-tracker/stats/config"
	"github.com/student/go-task-tracker/stats/internal/bootstrap"
)

func main() {
	cfg, err := config.LoadConfig(os.Getenv("configPath"))
	if err != nil {
		panic(fmt.Errorf("ошибка загрузки конфигурации: %w", err))
	}
	statsStorage := bootstrap.InitPGStorage(cfg)
	defer statsStorage.Close()
	redisStorage := bootstrap.InitRedisStorage(cfg)
	defer redisStorage.Close()
	statsApp := bootstrap.InitStatsApp(cfg, statsStorage, redisStorage)
	bootstrap.AppRun(statsApp)
}
