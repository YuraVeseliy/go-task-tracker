package config

import (
	"errors"

	"github.com/student/go-task-tracker/internal/config"
)

type Config struct {
	config.Common  `yaml:",inline"`
	RedisAddr      string `yaml:"redis_addr"`
	TaskTarget     string `yaml:"task_grpc_target"`
	AcademicTarget string `yaml:"academic_grpc_target"`
}

func LoadConfig(filename string) (Config, error) {
	var cfg Config
	if err := config.Read(filename, &cfg); err != nil {
		return Config{}, err
	}
	if err := cfg.Common.ApplyEnv(); err != nil {
		return Config{}, err
	}
	if cfg.Kafka.TaskTopic == cfg.Kafka.AcademicTopic {
		return Config{}, errors.New("task and academic Kafka topics must be distinct")
	}
	cfg.RedisAddr = config.Env("REDIS_ADDR", cfg.RedisAddr)
	cfg.TaskTarget = config.Env("TASK_GRPC_TARGET", cfg.TaskTarget)
	cfg.AcademicTarget = config.Env("ACADEMIC_GRPC_TARGET", cfg.AcademicTarget)
	return cfg, nil
}
