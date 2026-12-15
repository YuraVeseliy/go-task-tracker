package config

import "github.com/student/go-task-tracker/internal/config"

type Config struct {
	config.Common `yaml:",inline"`
}

func LoadConfig(filename string) (Config, error) {
	var cfg Config
	if err := config.Read(filename, &cfg); err != nil {
		return Config{}, err
	}
	if err := cfg.Common.ApplyEnv(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}
