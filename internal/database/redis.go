package database

import (
	"context"

	"github.com/redis/go-redis/v9"
)

var Redis *redis.Client

func CreateRedisClient() (*redis.Client, error) {
	Redis = redis.NewClient(&redis.Options{
		Addr: "redis:6379",
	})

	return Redis, Redis.Ping(context.Background()).Err()
}
