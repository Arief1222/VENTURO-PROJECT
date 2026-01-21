package cache

import (
	"context"
	"fmt"
	"log"
	"time"

	"venturo-go-skeleton/internal/config"

	"github.com/redis/go-redis/v9"
)

var RedisClient *redis.Client

func InitRedis(cfg *config.Config) {
	RedisClient = redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%d", cfg.Redis.Host, cfg.Redis.Port),
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := RedisClient.Ping(ctx).Err(); err != nil {
		log.Fatal("Failed to connect to Redis:", err)
	}

	log.Println("Redis connected successfully")
}

func GetRedis() *redis.Client {
	return RedisClient
}

func SetCache(key string, value interface{}, expiration time.Duration) error {
	ctx := context.Background()
	return RedisClient.Set(ctx, key, value, expiration).Err()
}

func GetCache(key string) (string, error) {
	ctx := context.Background()
	return RedisClient.Get(ctx, key).Result()
}

func DelCache(key string) error {
	ctx := context.Background()
	return RedisClient.Del(ctx, key).Err()
}

func GetRedisStore(maxIdle int, secret []byte) (*redis.Client, error) {
	return RedisClient, nil
}

func CloseRedis() error {
	if RedisClient == nil {
		return nil
	}

	if err := RedisClient.Close(); err != nil {
		return fmt.Errorf("failed to close redis: %w", err)
	}

	log.Println("Redis connection closed successfully")
	return nil
}
