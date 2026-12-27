package database

import (
	"context"
	"errors"
	"os"

	"github.com/redis/go-redis/v9"
)

var Redis *redis.Client

func CreateRedisClient() (*redis.Client, error) {
	password := os.Getenv("REDIS_PASSWORD")

	if password == "" {
		return nil, errors.New("redis password is required")
	}

	Redis = redis.NewClient(&redis.Options{
		Addr:     "redis:6379",
		Password: password,
	})

	return Redis, Redis.Ping(context.Background()).Err()
}
