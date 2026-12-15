package bootstrap

import (
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/student/go-task-tracker/stats/config"
	"github.com/student/go-task-tracker/stats/internal/storage/redisstorage"
)

func InitRedisStorage(cfg config.Config) *redisstorage.RedisCache {
	redisClient := redis.NewClient(&redis.Options{
		Addr:        cfg.RedisAddr,
		DialTimeout: time.Second, ReadTimeout: time.Second, WriteTimeout: time.Second, MaxRetries: -1,
	})
	return redisstorage.NewRedisCache(redisClient, time.Minute)
}
