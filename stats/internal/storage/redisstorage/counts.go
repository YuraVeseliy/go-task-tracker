package redisstorage

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/redis/go-redis/v9"
	"github.com/student/go-task-tracker/stats/internal/models"
)

func (r *RedisCache) GetCounts(ctx context.Context, userID string) (models.Counts, bool, error) {
	data, err := r.client.Get(ctx, cacheKey(userID)).Bytes()
	if errors.Is(err, redis.Nil) {
		return models.Counts{}, false, nil
	}
	if err != nil {
		return models.Counts{}, false, err
	}
	var counts models.Counts
	if err := json.Unmarshal(data, &counts); err != nil {
		return models.Counts{}, false, fmt.Errorf("decode cached counts: %w", err)
	}
	return counts, true, nil
}

func (r *RedisCache) SetCounts(ctx context.Context, userID string, counts models.Counts) error {
	data, err := json.Marshal(counts)
	if err != nil {
		return fmt.Errorf("encode cached counts: %w", err)
	}
	return r.client.Set(ctx, cacheKey(userID), data, r.ttl).Err()
}

func (r *RedisCache) DeleteCounts(ctx context.Context, userID string) error {
	return r.client.Del(ctx, cacheKey(userID)).Err()
}

func cacheKey(userID string) string {
	return "stats:" + userID
}
