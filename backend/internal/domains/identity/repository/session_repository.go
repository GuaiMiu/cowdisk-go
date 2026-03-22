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

// SessionRepository wraps auth session persistence.
type SessionRepository interface {
	Create(session *authmodel.Session) error
	GetByID(id string) (*authmodel.Session, error)
	GetByTokenHash(tokenHash string) (*authmodel.Session, error)
	ListActiveByUserID(userID uint64, now time.Time) ([]authmodel.Session, error)
	RevokeByIDForUser(id string, userID uint64, at time.Time) (bool, error)
	UpdateLastSeen(tokenHash string, at time.Time) error
}

type dbSessionRepository struct {
	dbClient *gorm.DB
}

type cachedSessionRepository struct {
	dbRepo        *dbSessionRepository
	client        *redis.Client
	opTimeout     time.Duration
	cacheTTL      time.Duration
	cooldown      time.Duration
	disabledUntil atomic.Int64
}

func NewSessionRepository(dbClient *gorm.DB, client *redis.Client) SessionRepository {
	dbRepo := &dbSessionRepository{dbClient: dbClient}
	if client == nil {
		return dbRepo
	}
	return &cachedSessionRepository{
		dbRepo:    dbRepo,
		client:    client,
		opTimeout: 200 * time.Millisecond,
		cacheTTL:  10 * time.Minute,
		cooldown:  30 * time.Second,
	}
}

func (r *dbSessionRepository) Create(session *authmodel.Session) error {
	return r.dbClient.Create(session).Error
}

func (r *dbSessionRepository) GetByID(id string) (*authmodel.Session, error) {
	var session authmodel.Session
	err := r.dbClient.First(&session, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &session, nil
}

func (r *dbSessionRepository) GetByTokenHash(tokenHash string) (*authmodel.Session, error) {
	var session authmodel.Session
	err := r.dbClient.Where("token_hash = ?", tokenHash).First(&session).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &session, nil
}

func (r *dbSessionRepository) ListActiveByUserID(userID uint64, now time.Time) ([]authmodel.Session, error) {
	var sessions []authmodel.Session
	err := r.dbClient.
		Where("user_id = ? AND revoked_at IS NULL AND expires_at > ?", userID, now).
		Order("created_at DESC").
		Find(&sessions).Error
	return sessions, err
}

func (r *dbSessionRepository) RevokeByIDForUser(id string, userID uint64, at time.Time) (bool, error) {
	result := r.dbClient.Model(&authmodel.Session{}).
		Where("id = ? AND user_id = ? AND revoked_at IS NULL", id, userID).
		Update("revoked_at", at)
	if result.Error != nil {
		return false, result.Error
	}
	return result.RowsAffected > 0, nil
}

func (r *dbSessionRepository) UpdateLastSeen(tokenHash string, at time.Time) error {
	return r.dbClient.Model(&authmodel.Session{}).Where("token_hash = ?", tokenHash).Update("last_seen_at", at).Error
}

func (r *cachedSessionRepository) Create(session *authmodel.Session) error {
	if err := r.dbRepo.Create(session); err != nil {
		return err
	}
	r.cacheSession(session)
	return nil
}

func (r *cachedSessionRepository) GetByTokenHash(tokenHash string) (*authmodel.Session, error) {
	now := time.Now()
	if !r.inCooldown(now) {
		revoked, err := r.isRevoked(tokenHash)
		if err == nil && revoked {
			return nil, nil
		}
		if err != nil {
			r.enterCooldown(now)
			slog.Warn("session revoked flag read failed, fallback to dbClient", "error", err)
		}

		session, err := r.getCachedSession(tokenHash)
		if err == nil && session != nil {
			return session, nil
		}
		if err != nil {
			r.enterCooldown(now)
			slog.Warn("session redis read failed, fallback to dbClient", "error", err)
		}
	}

	session, err := r.dbRepo.GetByTokenHash(tokenHash)
	if err != nil || session == nil {
		return session, err
	}
	if session.RevokedAt != nil || !session.ExpiresAt.After(now) {
		return nil, nil
	}
	r.cacheSession(session)
	return session, nil
}

func (r *cachedSessionRepository) GetByID(id string) (*authmodel.Session, error) {
	return r.dbRepo.GetByID(id)
}

func (r *cachedSessionRepository) ListActiveByUserID(userID uint64, now time.Time) ([]authmodel.Session, error) {
	return r.dbRepo.ListActiveByUserID(userID, now)
}

func (r *cachedSessionRepository) RevokeByIDForUser(id string, userID uint64, at time.Time) (bool, error) {
	session, err := r.dbRepo.GetByID(id)
	if err != nil {
		return false, err
	}
	if session == nil || session.UserID != userID || session.RevokedAt != nil {
		return false, nil
	}

	ok, err := r.dbRepo.RevokeByIDForUser(id, userID, at)
	if err != nil || !ok {
		return ok, err
	}
	r.deleteCachedSession(session.TokenHash)
	r.markRevoked(session.TokenHash, session.ExpiresAt, at)
	return true, nil
}

func (r *cachedSessionRepository) UpdateLastSeen(tokenHash string, at time.Time) error {
	if err := r.dbRepo.UpdateLastSeen(tokenHash, at); err != nil {
		return err
	}
	r.deleteCachedSession(tokenHash)
	return nil
}

func (r *cachedSessionRepository) getCachedSession(tokenHash string) (*authmodel.Session, error) {
	ctx, cancel := context.WithTimeout(context.Background(), r.opTimeout)
	defer cancel()

	raw, err := r.client.Get(ctx, r.sessionKey(tokenHash)).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return nil, nil
		}
		return nil, err
	}

	var session authmodel.Session
	if err := json.Unmarshal([]byte(raw), &session); err != nil {
		return nil, err
	}
	return &session, nil
}

func (r *cachedSessionRepository) cacheSession(session *authmodel.Session) {
	if session == nil || r.inCooldown(time.Now()) {
		return
	}
	if session.RevokedAt != nil {
		return
	}

	ttl := time.Until(session.ExpiresAt)
	if ttl <= 0 {
		return
	}
	if ttl > r.cacheTTL {
		ttl = r.cacheTTL
	}

	payload, err := json.Marshal(session)
	if err != nil {
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), r.opTimeout)
	defer cancel()

	if err := r.client.Set(ctx, r.sessionKey(session.TokenHash), payload, ttl).Err(); err != nil {
		r.enterCooldown(time.Now())
		slog.Warn("session redis cache write failed", "error", err)
	}
}

func (r *cachedSessionRepository) sessionKey(tokenHash string) string {
	return fmt.Sprintf("auth:session:token:%s", tokenHash)
}

func (r *cachedSessionRepository) revokedKey(tokenHash string) string {
	return fmt.Sprintf("auth:session:revoked:%s", tokenHash)
}

func (r *cachedSessionRepository) isRevoked(tokenHash string) (bool, error) {
	if r.inCooldown(time.Now()) {
		return false, nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), r.opTimeout)
	defer cancel()

	exists, err := r.client.Exists(ctx, r.revokedKey(tokenHash)).Result()
	if err != nil {
		return false, err
	}
	return exists > 0, nil
}

func (r *cachedSessionRepository) markRevoked(tokenHash string, expiresAt time.Time, now time.Time) {
	if r.inCooldown(now) {
		return
	}

	ttl := time.Until(expiresAt)
	if ttl <= 0 {
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), r.opTimeout)
	defer cancel()

	if err := r.client.Set(ctx, r.revokedKey(tokenHash), "1", ttl).Err(); err != nil {
		r.enterCooldown(now)
		slog.Warn("session redis revoked mark write failed", "token_hash", tokenHash, "error", err)
	}
}

func (r *cachedSessionRepository) deleteCachedSession(tokenHash string) {
	ctx, cancel := context.WithTimeout(context.Background(), r.opTimeout)
	defer cancel()

	if err := r.client.Del(ctx, r.sessionKey(tokenHash)).Err(); err != nil {
		r.enterCooldown(time.Now())
		slog.Warn("session redis delete failed", "token_hash", tokenHash, "error", err)
	}
}

func (r *cachedSessionRepository) inCooldown(now time.Time) bool {
	return r.disabledUntil.Load() > now.UnixNano()
}

func (r *cachedSessionRepository) enterCooldown(now time.Time) {
	r.disabledUntil.Store(now.Add(r.cooldown).UnixNano())
}

