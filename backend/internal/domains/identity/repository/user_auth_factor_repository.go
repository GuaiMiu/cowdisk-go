package repository

import (
	"errors"

	authmodel "backend/internal/domains/identity/model"

	"gorm.io/gorm"
)

// UserAuthFactorRepository 负责用户认证因子的通用读写。
type UserAuthFactorRepository interface {
	GetByUserIDAndType(userID uint64, factorType string) (*authmodel.UserAuthFactor, error)
	Create(factor *authmodel.UserAuthFactor) error
	Save(factor *authmodel.UserAuthFactor) error
	DeleteByUserIDAndType(userID uint64, factorType string) error
}

type userAuthFactorRepository struct {
	dbClient *gorm.DB
}

func NewUserAuthFactorRepository(dbClient *gorm.DB) UserAuthFactorRepository {
	return &userAuthFactorRepository{dbClient: dbClient}
}

func (r *userAuthFactorRepository) GetByUserIDAndType(userID uint64, factorType string) (*authmodel.UserAuthFactor, error) {
	var factor authmodel.UserAuthFactor
	err := r.dbClient.First(&factor, "user_id = ? AND type = ?", userID, factorType).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &factor, nil
}

func (r *userAuthFactorRepository) Create(factor *authmodel.UserAuthFactor) error {
	return r.dbClient.Create(factor).Error
}

func (r *userAuthFactorRepository) Save(factor *authmodel.UserAuthFactor) error {
	// 认证因子按实体保存，避免仓储接口继续按字段膨胀。
	return r.dbClient.Save(factor).Error
}

func (r *userAuthFactorRepository) DeleteByUserIDAndType(userID uint64, factorType string) error {
	return r.dbClient.Delete(&authmodel.UserAuthFactor{}, "user_id = ? AND type = ?", userID, factorType).Error
}

