package repository

import (
	"context"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

// InfoRepository 负责探测系统依赖的基础连通性。
type InfoRepository interface {
	PingDatabase(ctx context.Context) error
	PingRedis(ctx context.Context) error
	RedisEnabled() bool
}

type infoRepository struct {
	dbClient    *gorm.DB
	redisClient *redis.Client
}

func NewInfoRepository(dbClient *gorm.DB, redisClient *redis.Client) InfoRepository {
	return &infoRepository{
		dbClient:    dbClient,
		redisClient: redisClient,
	}
}

func (r *infoRepository) PingDatabase(ctx context.Context) error {
	sqlDB, err := r.dbClient.DB()
	if err != nil {
		return err
	}
	return sqlDB.PingContext(ctx)
}

func (r *infoRepository) PingRedis(ctx context.Context) error {
	if r.redisClient == nil {
		return nil
	}
	return r.redisClient.Ping(ctx).Err()
}

func (r *infoRepository) RedisEnabled() bool {
	return r.redisClient != nil
}

