package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync/atomic"
	"time"

	"github.com/redis/go-redis/v9"

	"backend/internal/errs"
	identitymodel "backend/internal/domains/identity/model"
	"backend/internal/domains/identity/repository"
)

type Config struct {
	AppName            string
	TokenExpireHour    int64
	LoginMaxFailures   int32
	LoginFailureWindow time.Duration
	LoginLockDuration  time.Duration
	EmailCodeTTL       time.Duration
	EmailCodeCooldown  time.Duration
	LoginChallengeTTL  time.Duration
	Email              EmailConfig
}

type EmailConfig struct {
	SMTPHost     string
	SMTPPort     int
	SMTPUsername string
	SMTPPassword string
	FromAddress  string
}

type LoginLockManager interface {
	Check(user *identitymodel.User, now time.Time) error
	RecordFailure(user *identitymodel.User, now time.Time) error
	RecordSuccess(user *identitymodel.User, now time.Time, ip string) error
}

type dbLoginLockManager struct {
	userRepo repository.UserRepository
	cfg      Config
}

type redisLoginLockManager struct {
	userRepo  repository.UserRepository
	client    *redis.Client
	cfg       Config
	prefix    string
	opTimeout time.Duration
}

type fallbackLoginLockManager struct {
	primary       LoginLockManager
	fallback      LoginLockManager
	cooldown      time.Duration
	disabledUntil atomic.Int64
}

type redisLockState struct {
	Count       int32 `json:"count"`
	WindowStart int64 `json:"window_start"`
	LockedUntil int64 `json:"locked_until"`
}

func NewDBLoginLockManager(userRepo repository.UserRepository, cfg Config) LoginLockManager {
	return &dbLoginLockManager{userRepo: userRepo, cfg: normalizeConfig(cfg)}
}

func NewRedisLoginLockManager(userRepo repository.UserRepository, client *redis.Client, cfg Config) LoginLockManager {
	dbManager := NewDBLoginLockManager(userRepo, cfg)
	if client == nil {
		return dbManager
	}

	redisManager := &redisLoginLockManager{
		userRepo:  userRepo,
		client:    client,
		cfg:       normalizeConfig(cfg),
		prefix:    "auth:login_lock:",
		opTimeout: 200 * time.Millisecond,
	}
	return &fallbackLoginLockManager{
		primary:  redisManager,
		fallback: dbManager,
		cooldown: 30 * time.Second,
	}
}

func normalizeConfig(cfg Config) Config {
	if strings.TrimSpace(cfg.AppName) == "" {
		cfg.AppName = "cowdisk-go"
	}
	if cfg.TokenExpireHour <= 0 {
		cfg.TokenExpireHour = 24
	}
	if cfg.LoginMaxFailures <= 0 {
		cfg.LoginMaxFailures = 5
	}
	if cfg.LoginFailureWindow <= 0 {
		cfg.LoginFailureWindow = 10 * time.Minute
	}
	if cfg.LoginLockDuration <= 0 {
		cfg.LoginLockDuration = time.Hour
	}
	if cfg.EmailCodeTTL <= 0 {
		cfg.EmailCodeTTL = 5 * time.Minute
	}
	if cfg.EmailCodeCooldown <= 0 {
		cfg.EmailCodeCooldown = time.Minute
	}
	if cfg.LoginChallengeTTL <= 0 {
		cfg.LoginChallengeTTL = 10 * time.Minute
	}
	return cfg
}

func (m *dbLoginLockManager) Check(user *identitymodel.User, now time.Time) error {
	if user.LockedUntil != nil && user.LockedUntil.After(now) {
		return errs.New(errs.CodeUserLocked)
	}
	return nil
}

func (m *dbLoginLockManager) RecordFailure(user *identitymodel.User, now time.Time) error {
	windowStart := now
	count := int32(1)

	if user.LoginFailWindowStart != nil && now.Sub(*user.LoginFailWindowStart) <= m.cfg.LoginFailureWindow {
		windowStart = *user.LoginFailWindowStart
		count = user.LoginErrorCount + 1
	}

	var lockedUntil *time.Time
	if count >= m.cfg.LoginMaxFailures {
		lockAt := now.Add(m.cfg.LoginLockDuration)
		lockedUntil = &lockAt
	}

	if err := m.userRepo.UpdateLoginState(user.ID, count, &windowStart, lockedUntil); err != nil {
		return err
	}
	if lockedUntil != nil {
		return errs.New(errs.CodeUserLocked)
	}
	return nil
}

func (m *dbLoginLockManager) RecordSuccess(user *identitymodel.User, now time.Time, ip string) error {
	return m.userRepo.MarkLoginSuccess(user.ID, now, ip)
}

func (m *redisLoginLockManager) Check(user *identitymodel.User, now time.Time) error {
	state, err := m.getState(user.Username)
	if err != nil {
		return err
	}
	if state.LockedUntil > now.Unix() {
		return errs.New(errs.CodeUserLocked)
	}
	return nil
}

func (m *redisLoginLockManager) RecordFailure(user *identitymodel.User, now time.Time) error {
	state, err := m.getState(user.Username)
	if err != nil {
		return err
	}

	windowStart := now.Unix()
	count := int32(1)
	if state.WindowStart > 0 && now.Sub(time.Unix(state.WindowStart, 0)) <= m.cfg.LoginFailureWindow {
		windowStart = state.WindowStart
		count = state.Count + 1
	}

	lockedUntil := int64(0)
	ttl := m.cfg.LoginFailureWindow
	if count >= m.cfg.LoginMaxFailures {
		lockedUntil = now.Add(m.cfg.LoginLockDuration).Unix()
		ttl = m.cfg.LoginLockDuration
	}

	if err := m.saveState(user.Username, redisLockState{
		Count:       count,
		WindowStart: windowStart,
		LockedUntil: lockedUntil,
	}, ttl); err != nil {
		return err
	}
	if lockedUntil > 0 {
		return errs.New(errs.CodeUserLocked)
	}
	return nil
}

func (m *redisLoginLockManager) RecordSuccess(user *identitymodel.User, now time.Time, ip string) error {
	ctx, cancel := context.WithTimeout(context.Background(), m.opTimeout)
	defer cancel()

	if err := m.client.Del(ctx, m.key(user.Username)).Err(); err != nil {
		return err
	}
	return m.userRepo.MarkLoginSuccess(user.ID, now, ip)
}

func (m *redisLoginLockManager) getState(username string) (redisLockState, error) {
	ctx, cancel := context.WithTimeout(context.Background(), m.opTimeout)
	defer cancel()

	raw, err := m.client.Get(ctx, m.key(username)).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return redisLockState{}, nil
		}
		return redisLockState{}, err
	}

	var state redisLockState
	if err := json.Unmarshal([]byte(raw), &state); err != nil {
		return redisLockState{}, err
	}
	return state, nil
}

func (m *redisLoginLockManager) saveState(username string, state redisLockState, ttl time.Duration) error {
	payload, err := json.Marshal(state)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), m.opTimeout)
	defer cancel()

	return m.client.Set(ctx, m.key(username), payload, ttl).Err()
}

func (m *redisLoginLockManager) key(username string) string {
	return fmt.Sprintf("%s%s", m.prefix, username)
}

func (m *fallbackLoginLockManager) Check(user *identitymodel.User, now time.Time) error {
	if m.inCooldown(now) {
		return m.fallback.Check(user, now)
	}
	if err := m.primary.Check(user, now); err != nil {
		if isFallbackCandidate(err) {
			m.enterCooldown(now)
			slog.Warn("redis login lock check failed, fallback to db", "username", user.Username, "error", err)
			return m.fallback.Check(user, now)
		}
		return err
	}
	return nil
}

func (m *fallbackLoginLockManager) RecordFailure(user *identitymodel.User, now time.Time) error {
	if m.inCooldown(now) {
		return m.fallback.RecordFailure(user, now)
	}
	if err := m.primary.RecordFailure(user, now); err != nil {
		if isFallbackCandidate(err) {
			m.enterCooldown(now)
			slog.Warn("redis login lock failure write failed, fallback to db", "username", user.Username, "error", err)
			return m.fallback.RecordFailure(user, now)
		}
		return err
	}
	return nil
}

func (m *fallbackLoginLockManager) RecordSuccess(user *identitymodel.User, now time.Time, ip string) error {
	if m.inCooldown(now) {
		return m.fallback.RecordSuccess(user, now, ip)
	}
	if err := m.primary.RecordSuccess(user, now, ip); err != nil {
		if isFallbackCandidate(err) {
			m.enterCooldown(now)
			slog.Warn("redis login lock success cleanup failed, fallback to db", "username", user.Username, "error", err)
			return m.fallback.RecordSuccess(user, now, ip)
		}
		return err
	}
	return nil
}

func isFallbackCandidate(err error) bool {
	if err == nil {
		return false
	}
	if _, ok := errors.AsType[*errs.Error](err); ok {
		return false
	}
	return true
}

func (m *fallbackLoginLockManager) inCooldown(now time.Time) bool {
	return m.disabledUntil.Load() > now.UnixNano()
}

func (m *fallbackLoginLockManager) enterCooldown(now time.Time) {
	m.disabledUntil.Store(now.Add(m.cooldown).UnixNano())
}

