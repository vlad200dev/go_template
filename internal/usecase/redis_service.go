package usecase

import (
	"context"
	"simple_project/internal/infrastructure"
)

type RedisService struct {
	redisClient *infrastructure.RedisClient
}

func NewRedisService(redisClient *infrastructure.RedisClient) *RedisService {
	return &RedisService{redisClient: redisClient}
}

func (s *RedisService) Set(ctx context.Context, key string, value string) error {
	return s.redisClient.Set(ctx, key, value, 0).Err()
}

func (s *RedisService) Get(ctx context.Context, key string) (string, error) {
	val, err := s.redisClient.Get(ctx, key).Result()
	if err != nil {
		return "", err
	}

	return val, nil
}
