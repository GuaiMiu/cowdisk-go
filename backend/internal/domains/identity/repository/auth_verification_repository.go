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

// AuthVerificationRepository 负责统一验证码的存取与缓存。
type AuthVerificationRepository interface {
	Create(record *authmodel.AuthVerification) error
	GetLatest(target string, scene string) (*authmodel.AuthVerification, error)
	GetLatestActive(target string, scene string, now time.Time) (*authmodel.AuthVerification, error)
	MarkUsed(id string, target string, scene string, at time.Time) error
	DeleteExpired(now time.Time) error
}

type dbAuthVerificationRepository struct {
	dbClient *gorm.DB
}

type cachedAuthVerificationRepository struct {
	dbRepo        *dbAuthVerificationRepository
	client        *redis.Client
	opTimeout     time.Duration
	cooldown      time.Duration
	disabledUntil atomic.Int64
}

func NewAuthVerificationRepository(dbClient *gorm.DB, client *redis.Client) AuthVerificationRepository {
	dbRepo := &dbAuthVerificationRepository{dbClient: dbClient}
	if client == nil {
		return dbRepo
	}
	return &cachedAuthVerificationRepository{
		dbRepo:    dbRepo,
		client:    client,
		opTimeout: 200 * time.Millisecond,
		cooldown:  30 * time.Second,
	}
}

func (r *dbAuthVerificationRepository) Create(record *authmodel.AuthVerification) error {
	return r.dbClient.Create(record).Error
}

func (r *dbAuthVerificationRepository) GetLatest(target string, scene string) (*authmodel.AuthVerification, error) {
	var record authmodel.AuthVerification
	err := r.dbClient.
		Where("target = ? AND scene = ?", target, scene).
		Order("created_at DESC").
		First(&record).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &record, nil
}

func (r *dbAuthVerificationRepository) GetLatestActive(target string, scene string, now time.Time) (*authmodel.AuthVerification, error) {
	var record authmodel.AuthVerification
	err := r.dbClient.
		Where("target = ? AND scene = ? AND status = ? AND used_at IS NULL AND expires_at > ?", target, scene, "pending", now).
		Order("created_at DESC").
		First(&record).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &record, nil
}

func (r *dbAuthVerificationRepository) MarkUsed(id string, _ string, _ string, at time.Time) error {
	updates := map[string]interface{}{
		"status":  "used",
		"used_at": at,
	}
	return r.dbClient.Model(&authmodel.AuthVerification{}).Where("id = ?", id).Updates(updates).Error
}

func (r *dbAuthVerificationRepository) DeleteExpired(now time.Time) error {
	return r.dbClient.Where("expires_at <= ? AND status = ?", now, "pending").Delete(&authmodel.AuthVerification{}).Error
}

func (r *cachedAuthVerificationRepository) Create(record *authmodel.AuthVerification) error {
	if err := r.dbRepo.Create(record); err != nil {
		return err
	}
	r.cacheVerification(record)
	return nil
}

func (r *cachedAuthVerificationRepository) GetLatest(target string, scene string) (*authmodel.AuthVerification, error) {
	now := time.Now()
	if !r.inCooldown(now) {
		record, err := r.getCachedVerification(target, scene)
		if err == nil && record != nil {
			return record, nil
		}
		if err != nil {
			r.enterCooldown(now)
			slog.Warn("auth verification latest redis read failed, fallback to db", "target", target, "scene", scene, "error", err)
		}
	}
	return r.dbRepo.GetLatest(target, scene)
}

func (r *cachedAuthVerificationRepository) GetLatestActive(target string, scene string, now time.Time) (*authmodel.AuthVerification, error) {
	if !r.inCooldown(now) {
		record, err := r.getCachedVerification(target, scene)
		if err == nil && record != nil {
			// 缓存命中后仍校验有效期，避免 Redis 残留旧值影响登录。
			if record.Status == "pending" && record.UsedAt == nil && record.ExpiresAt.After(now) {
				return record, nil
			}
			r.deleteCachedVerification(target, scene)
		}
		if err != nil {
			r.enterCooldown(now)
			slog.Warn("auth verification redis read failed, fallback to db", "target", target, "scene", scene, "error", err)
		}
	}

	record, err := r.dbRepo.GetLatestActive(target, scene, now)
	if err != nil || record == nil {
		return record, err
	}
	r.cacheVerification(record)
	return record, nil
}

func (r *cachedAuthVerificationRepository) MarkUsed(id string, target string, scene string, at time.Time) error {
	if err := r.dbRepo.MarkUsed(id, target, scene, at); err != nil {
		return err
	}
	r.deleteCachedVerification(target, scene)
	return nil
}

func (r *cachedAuthVerificationRepository) DeleteExpired(now time.Time) error {
	return r.dbRepo.DeleteExpired(now)
}

func (r *cachedAuthVerificationRepository) getCachedVerification(target string, scene string) (*authmodel.AuthVerification, error) {
	ctx, cancel := context.WithTimeout(context.Background(), r.opTimeout)
	defer cancel()

	raw, err := r.client.Get(ctx, r.key(target, scene)).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return nil, nil
		}
		return nil, err
	}

	var record authmodel.AuthVerification
	if err := json.Unmarshal([]byte(raw), &record); err != nil {
		return nil, err
	}
	return &record, nil
}

func (r *cachedAuthVerificationRepository) cacheVerification(record *authmodel.AuthVerification) {
	if record == nil || r.inCooldown(time.Now()) {
		return
	}
	ttl := time.Until(record.ExpiresAt)
	if ttl <= 0 {
		return
	}

	payload, err := json.Marshal(record)
	if err != nil {
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), r.opTimeout)
	defer cancel()

	if err := r.client.Set(ctx, r.key(record.Target, record.Scene), payload, ttl).Err(); err != nil {
		r.enterCooldown(time.Now())
		slog.Warn("auth verification redis cache write failed", "target", record.Target, "scene", record.Scene, "error", err)
	}
}

func (r *cachedAuthVerificationRepository) deleteCachedVerification(target string, scene string) {
	ctx, cancel := context.WithTimeout(context.Background(), r.opTimeout)
	defer cancel()

	if err := r.client.Del(ctx, r.key(target, scene)).Err(); err != nil {
		r.enterCooldown(time.Now())
		slog.Warn("auth verification redis delete failed", "target", target, "scene", scene, "error", err)
	}
}

func (r *cachedAuthVerificationRepository) key(target string, scene string) string {
	return fmt.Sprintf("auth:verification:%s:%s", scene, target)
}

func (r *cachedAuthVerificationRepository) inCooldown(now time.Time) bool {
	return r.disabledUntil.Load() > now.UnixNano()
}

func (r *cachedAuthVerificationRepository) enterCooldown(now time.Time) {
	r.disabledUntil.Store(now.Add(r.cooldown).UnixNano())
}

