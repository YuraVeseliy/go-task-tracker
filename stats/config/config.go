package config

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"gopkg.in/yaml.v3"
)

type KafkaConfig struct {
	Brokers       []string `yaml:"brokers"`
	TaskTopic     string   `yaml:"task_topic"`
	AcademicTopic string   `yaml:"academic_topic"`
}

type Config struct {
	DatabaseURL    string      `yaml:"database_url"`
	GRPCAddr       string      `yaml:"grpc_addr"`
	HTTPAddr       string      `yaml:"http_addr"`
	Kafka          KafkaConfig `yaml:"kafka"`
	KafkaBrokers   []string    `yaml:"kafka_brokers"`
	RedisAddr      string      `yaml:"redis_addr"`
	TaskTarget     string      `yaml:"task_grpc_target"`
	AcademicTarget string      `yaml:"academic_grpc_target"`
}

func LoadConfig(filename string) (Config, error) {
	var cfg Config
	if err := Read(filename, &cfg); err != nil {
		return Config{}, err
	}
	if err := cfg.ApplyEnv(); err != nil {
		return Config{}, err
	}
	if cfg.Kafka.TaskTopic == cfg.Kafka.AcademicTopic {
		return Config{}, errors.New("task and academic Kafka topics must be distinct")
	}
	cfg.RedisAddr = Env("REDIS_ADDR", cfg.RedisAddr)
	cfg.TaskTarget = Env("TASK_GRPC_TARGET", cfg.TaskTarget)
	cfg.AcademicTarget = Env("ACADEMIC_GRPC_TARGET", cfg.AcademicTarget)
	return cfg, nil
}

func Read(filename string, target any) error {
	if strings.TrimSpace(filename) == "" {
		return errors.New("configPath is required")
	}
	data, err := os.ReadFile(filename)
	if err != nil {
		return fmt.Errorf("read config file: %w", err)
	}
	if err := yaml.Unmarshal(data, target); err != nil {
		return fmt.Errorf("parse config file: %w", err)
	}
	return nil
}

func (cfg *Config) ApplyEnv() error {
	cfg.DatabaseURL = Env("DATABASE_URL", cfg.DatabaseURL)
	cfg.GRPCAddr = Env("GRPC_ADDR", cfg.GRPCAddr)
	cfg.HTTPAddr = Env("HTTP_ADDR", cfg.HTTPAddr)
	if strings.TrimSpace(cfg.DatabaseURL) == "" {
		return errors.New("DATABASE_URL or database_url is required")
	}
	if strings.TrimSpace(cfg.GRPCAddr) == "" {
		return errors.New("GRPC_ADDR or grpc_addr is required")
	}
	if strings.TrimSpace(cfg.HTTPAddr) == "" {
		return errors.New("HTTP_ADDR or http_addr is required")
	}
	brokers := cfg.Kafka.Brokers
	if brokers == nil {
		brokers = cfg.KafkaBrokers
	}
	cfg.Kafka.Brokers = kafkaBrokers(brokers)
	if len(cfg.Kafka.Brokers) == 0 {
		return errors.New("KAFKA_BROKERS or kafka.brokers must contain at least one address")
	}

	cfg.Kafka.TaskTopic = kafkaTopic("KAFKA_TASK_TOPIC", cfg.Kafka.TaskTopic, "task.events")
	cfg.Kafka.AcademicTopic = kafkaTopic("KAFKA_ACADEMIC_TOPIC", cfg.Kafka.AcademicTopic, "academic.events")
	return nil
}

func Env(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}

func kafkaBrokers(configured []string) []string {
	if value := Env("KAFKA_BROKERS", ""); value != "" {
		configured = strings.Split(value, ",")
	}
	var brokers []string
	for _, address := range configured {
		if address = strings.TrimSpace(address); address != "" {
			brokers = append(brokers, address)
		}
	}
	return brokers
}

func kafkaTopic(envKey, configured, fallback string) string {
	if name := Env(envKey, strings.TrimSpace(configured)); name != "" {
		return name
	}
	return fallback
}
