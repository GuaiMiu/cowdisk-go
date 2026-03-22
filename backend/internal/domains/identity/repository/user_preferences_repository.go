package repository

import (
	"errors"

	authmodel "backend/internal/domains/identity/model"

	"gorm.io/gorm"
)

// UserPreferencesRepository 负责用户偏好配置表的读写。
type UserPreferencesRepository interface {
	GetByUserID(userID uint64) (*authmodel.UserPreferences, error)
	Create(preferences *authmodel.UserPreferences) error
	Save(preferences *authmodel.UserPreferences) error
}

type userPreferencesRepository struct {
	dbClient *gorm.DB
}

func NewUserPreferencesRepository(dbClient *gorm.DB) UserPreferencesRepository {
	return &userPreferencesRepository{dbClient: dbClient}
}

func (r *userPreferencesRepository) GetByUserID(userID uint64) (*authmodel.UserPreferences, error) {
	var preferences authmodel.UserPreferences
	err := r.dbClient.First(&preferences, "user_id = ?", userID).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &preferences, nil
}

func (r *userPreferencesRepository) Create(preferences *authmodel.UserPreferences) error {
	return r.dbClient.Create(preferences).Error
}

func (r *userPreferencesRepository) Save(preferences *authmodel.UserPreferences) error {
	// 偏好设置也按实体保存，方便后续前端按整页表单提交。
	return r.dbClient.Save(preferences).Error
}

