package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"sync/atomic"
	"time"

	authmodel "backend/internal/domains/identity/model"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

// AuthChallengeRepository 负责登录二阶段 challenge 的存取与缓存。
type AuthChallengeRepository interface {
	Create(challenge *authmodel.AuthChallenge) error
	GetByTokenHash(tokenHash string) (*authmodel.AuthChallenge, error)
	MarkVerified(id string, tokenHash string, at time.Time) error
	DeleteExpired(now time.Time) error
}

type dbAuthChallengeRepository struct {
	dbClient *gorm.DB
}

type cachedAuthChallengeRepository struct {
	dbRepo        *dbAuthChallengeRepository
	client        *redis.Client
	opTimeout     time.Duration
	cooldown      time.Duration
	disabledUntil atomic.Int64
}

func NewAuthChallengeRepository(dbClient *gorm.DB, client *redis.Client) AuthChallengeRepository {
	dbRepo := &dbAuthChallengeRepository{dbClient: dbClient}
	if client == nil {
		return dbRepo
	}
	return &cachedAuthChallengeRepository{
		dbRepo:    dbRepo,
		client:    client,
		opTimeout: 200 * time.Millisecond,
		cooldown:  30 * time.Second,
	}
}

func (r *dbAuthChallengeRepository) Create(challenge *authmodel.AuthChallenge) error {
	return r.dbClient.Create(challenge).Error
}

func (r *dbAuthChallengeRepository) GetByTokenHash(tokenHash string) (*authmodel.AuthChallenge, error) {
	var challenge authmodel.AuthChallenge
	err := r.dbClient.Where("token_hash = ?", tokenHash).First(&challenge).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &challenge, nil
}

func (r *dbAuthChallengeRepository) MarkVerified(id string, _ string, at time.Time) error {
	updates := map[string]interface{}{
		"status":      "verified",
		"verified_at": at,
	}
	return r.dbClient.Model(&authmodel.AuthChallenge{}).Where("id = ?", id).Updates(updates).Error
}

func (r *dbAuthChallengeRepository) DeleteExpired(now time.Time) error {
	return r.dbClient.Where("expires_at <= ? AND status = ?", now, "pending").Delete(&authmodel.AuthChallenge{}).Error
}

func (r *cachedAuthChallengeRepository) Create(challenge *authmodel.AuthChallenge) error {
	if err := r.dbRepo.Create(challenge); err != nil {
		return err
	}
	r.cacheChallenge(challenge)
	return nil
}

func (r *cachedAuthChallengeRepository) GetByTokenHash(tokenHash string) (*authmodel.AuthChallenge, error) {
	now := time.Now()
	if !r.inCooldown(now) {
		challenge, err := r.getCachedChallenge(tokenHash)
		if err == nil && challenge != nil {
			if challenge.Status == "pending" && challenge.VerifiedAt == nil && challenge.ExpiresAt.After(now) {
				return challenge, nil
			}
			r.deleteCachedChallenge(tokenHash)
		}
		if err != nil {
			r.enterCooldown(now)
			slog.Warn("auth challenge redis read failed, fallback to db", "error", err)
		}
	}

	challenge, err := r.dbRepo.GetByTokenHash(tokenHash)
	if err != nil || challenge == nil {
		return challenge, err
	}
	r.cacheChallenge(challenge)
	return challenge, nil
}

func (r *cachedAuthChallengeRepository) MarkVerified(id string, tokenHash string, at time.Time) error {
	if err := r.dbRepo.MarkVerified(id, tokenHash, at); err != nil {
		return err
	}
	r.deleteCachedChallenge(tokenHash)
	return nil
}

func (r *cachedAuthChallengeRepository) DeleteExpired(now time.Time) error {
	return r.dbRepo.DeleteExpired(now)
}

func (r *cachedAuthChallengeRepository) getCachedChallenge(tokenHash string) (*authmodel.AuthChallenge, error) {
	ctx, cancel := context.WithTimeout(context.Background(), r.opTimeout)
	defer cancel()

	raw, err := r.client.Get(ctx, r.key(tokenHash)).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return nil, nil
		}
		return nil, err
	}

	var challenge authmodel.AuthChallenge
	if err := json.Unmarshal([]byte(raw), &challenge); err != nil {
		return nil, err
	}
	return &challenge, nil
}

func (r *cachedAuthChallengeRepository) cacheChallenge(challenge *authmodel.AuthChallenge) {
	if challenge == nil || r.inCooldown(time.Now()) {
		return
	}
	ttl := time.Until(challenge.ExpiresAt)
	if ttl <= 0 {
		return
	}

	payload, err := json.Marshal(challenge)
	if err != nil {
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), r.opTimeout)
	defer cancel()

	if err := r.client.Set(ctx, r.key(challenge.TokenHash), payload, ttl).Err(); err != nil {
		r.enterCooldown(time.Now())
		slog.Warn("auth challenge redis cache write failed", "error", err)
	}
}

func (r *cachedAuthChallengeRepository) deleteCachedChallenge(tokenHash string) {
	ctx, cancel := context.WithTimeout(context.Background(), r.opTimeout)
	defer cancel()

	if err := r.client.Del(ctx, r.key(tokenHash)).Err(); err != nil {
		r.enterCooldown(time.Now())
		slog.Warn("auth challenge redis delete failed", "error", err)
	}
}

func (r *cachedAuthChallengeRepository) key(tokenHash string) string {
	return fmt.Sprintf("auth:challenge:%s", tokenHash)
}

func (r *cachedAuthChallengeRepository) inCooldown(now time.Time) bool {
	return r.disabledUntil.Load() > now.UnixNano()
}

func (r *cachedAuthChallengeRepository) enterCooldown(now time.Time) {
	r.disabledUntil.Store(now.Add(r.cooldown).UnixNano())
}

