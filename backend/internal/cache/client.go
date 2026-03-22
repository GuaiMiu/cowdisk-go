package cache

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

// OpenOptional 在未启用 Redis 时返回 nil；启用后会校验连通性。
func OpenOptional(enabled bool, addr string, password string, db int) (*redis.Client, error) {
	if !enabled {
		return nil, nil
	}

	client := redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: password,
		DB:       db,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		_ = client.Close()
		return nil, err
	}

	return client, nil
}

