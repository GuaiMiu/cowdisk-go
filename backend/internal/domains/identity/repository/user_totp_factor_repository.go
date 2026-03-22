package repository

import (
	"errors"

	authmodel "backend/internal/domains/identity/model"

	"gorm.io/gorm"
)

// UserTotpFactorRepository 负责 TOTP 因子配置表的读写。
type UserTotpFactorRepository interface {
	GetByFactorID(factorID string) (*authmodel.UserTotpFactor, error)
	Create(factor *authmodel.UserTotpFactor) error
	Save(factor *authmodel.UserTotpFactor) error
	DeleteByFactorID(factorID string) error
}

type userTotpFactorRepository struct {
	dbClient *gorm.DB
}

func NewUserTotpFactorRepository(dbClient *gorm.DB) UserTotpFactorRepository {
	return &userTotpFactorRepository{dbClient: dbClient}
}

func (r *userTotpFactorRepository) GetByFactorID(factorID string) (*authmodel.UserTotpFactor, error) {
	var factor authmodel.UserTotpFactor
	err := r.dbClient.First(&factor, "factor_id = ?", factorID).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &factor, nil
}

func (r *userTotpFactorRepository) Create(factor *authmodel.UserTotpFactor) error {
	return r.dbClient.Create(factor).Error
}

func (r *userTotpFactorRepository) Save(factor *authmodel.UserTotpFactor) error {
	// TOTP 因子按实体保存，避免后续围绕 enabled/confirmed_at 再长出碎接口。
	return r.dbClient.Save(factor).Error
}

func (r *userTotpFactorRepository) DeleteByFactorID(factorID string) error {
	return r.dbClient.Delete(&authmodel.UserTotpFactor{}, "factor_id = ?", factorID).Error
}

