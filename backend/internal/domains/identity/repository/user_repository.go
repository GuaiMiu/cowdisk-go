package repository

import (
	"errors"
	"time"

	identitymodel "backend/internal/domains/identity/model"

	"gorm.io/gorm"
)

// UserRepository wraps auth user persistence.
type UserRepository interface {
	GetByID(id uint64) (*identitymodel.User, error)
	GetByUsername(username string) (*identitymodel.User, error)
	GetByEmail(email string) (*identitymodel.User, error)
	GetByUsernameOrEmail(account string) (*identitymodel.User, error)
	Create(user *identitymodel.User) error
	UpdateProfile(user *identitymodel.User) error
	UpdatePassword(userID uint64, passwordHash string) error
	UpdateEmailVerified(userID uint64, verified bool) error
	UpdateLastLoginTime(userID uint64, at time.Time) error
	UpdateLoginState(userID uint64, count int32, windowStart *time.Time, lockedUntil *time.Time) error
	MarkLoginSuccess(userID uint64, at time.Time, ip string) error
}

type userRepository struct {
	dbClient *gorm.DB
}

func NewUserRepository(dbClient *gorm.DB) UserRepository {
	return &userRepository{dbClient: dbClient}
}

func (r *userRepository) GetByID(id uint64) (*identitymodel.User, error) {
	var user identitymodel.User
	err := r.dbClient.First(&user, id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &user, nil
}

func (r *userRepository) GetByUsername(username string) (*identitymodel.User, error) {
	var user identitymodel.User
	err := r.dbClient.Where("username = ?", username).First(&user).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &user, nil
}

func (r *userRepository) GetByEmail(email string) (*identitymodel.User, error) {
	var user identitymodel.User
	err := r.dbClient.Where("email = ?", email).First(&user).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &user, nil
}

func (r *userRepository) GetByUsernameOrEmail(account string) (*identitymodel.User, error) {
	var user identitymodel.User
	err := r.dbClient.Where("username = ? OR email = ?", account, account).First(&user).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &user, nil
}

func (r *userRepository) Create(user *identitymodel.User) error {
	return r.dbClient.Create(user).Error
}

func (r *userRepository) UpdateProfile(user *identitymodel.User) error {
	// 个人资料只允许覆盖可编辑字段，避免把登录态或安全字段一并带回写库。
	updates := map[string]interface{}{
		"nickname":       user.Nickname,
		"email":          user.Email,
		"email_verified": user.EmailVerified,
		"updated_by":     user.ID,
	}
	return r.dbClient.Model(&identitymodel.User{}).Where("id = ?", user.ID).Updates(updates).Error
}

func (r *userRepository) UpdatePassword(userID uint64, passwordHash string) error {
	updates := map[string]interface{}{
		"password_hash": passwordHash,
		"updated_by":    userID,
	}
	return r.dbClient.Model(&identitymodel.User{}).Where("id = ?", userID).Updates(updates).Error
}

func (r *userRepository) UpdateEmailVerified(userID uint64, verified bool) error {
	return r.dbClient.Model(&identitymodel.User{}).Where("id = ?", userID).Update("email_verified", verified).Error
}

func (r *userRepository) UpdateLastLoginTime(userID uint64, at time.Time) error {
	return r.dbClient.Model(&identitymodel.User{}).Where("id = ?", userID).Update("last_login_time", at).Error
}

func (r *userRepository) UpdateLoginState(userID uint64, count int32, windowStart *time.Time, lockedUntil *time.Time) error {
	updates := map[string]interface{}{
		"login_error_count":       count,
		"login_fail_window_start": windowStart,
		"locked_until":            lockedUntil,
	}
	return r.dbClient.Model(&identitymodel.User{}).Where("id = ?", userID).Updates(updates).Error
}

func (r *userRepository) MarkLoginSuccess(userID uint64, at time.Time, ip string) error {
	updates := map[string]interface{}{
		"last_login_time":         at,
		"last_login_ip":           ip,
		"login_error_count":       0,
		"login_fail_window_start": nil,
		"locked_until":            nil,
	}
	return r.dbClient.Model(&identitymodel.User{}).Where("id = ?", userID).Updates(updates).Error
}
