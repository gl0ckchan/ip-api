package repository_redis

import (
	"context"
	"fmt"

	"ip-api/internal/config"

	"github.com/redis/go-redis/v9"
)

type RedisStorage struct {
	Client *redis.Client
}

func New(ctx context.Context, cfg *config.Config) (*RedisStorage, error) {
	db := redis.NewClient(&redis.Options{
		Addr:     cfg.RedisAddress,
		Password: cfg.RedisPassword,
	})

	if err := db.Ping(ctx).Err(); err != nil {
		fmt.Printf("failed to connect to redis server: %v\n", err)
		return nil, err
	}

	return &RedisStorage{
		Client: db,
	}, nil
}

func (rs *RedisStorage) Close() error {
	if rs.Client != nil {
		return rs.Client.Close()
	}
	return nil
}

func (rs *RedisStorage) Insert(ip, result string) error {
	err := rs.Client.HSet(context.Background(), "ips", ip, result).Err()
	if err != nil {
		return err
	}

	return nil
}

func (rs *RedisStorage) GetByIP(ip string) (string, error) {
	value, err := rs.Client.HGet(context.Background(), "ips", ip).Result()
	if err != nil {
		return "", err
	}

	return value, nil
}

func (rs *RedisStorage) Count() (int64, error) {
	count, err := rs.Client.HLen(context.Background(), "ips").Result()
	if err != nil {
		return -1, fmt.Errorf("error getting DBSIZE: %v", err)
	}

	return count, nil
}

func (rs *RedisStorage) IncrementValue(key string) (int64, error) {
	incrementedValue, err := rs.Client.Incr(context.Background(), key).Result()
	if err != nil {
		return -1, fmt.Errorf("error incrementing %s: %v", key, err)
	}

	return incrementedValue, nil
}

func (rs *RedisStorage) GetValue(key string) (string, error) {
	val, err := rs.Client.Get(context.Background(), key).Result()
	if err != nil {
		return "", err
	}
	return val, nil
}
