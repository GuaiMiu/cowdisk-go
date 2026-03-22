package repository

import (
	"errors"
	"time"

	authmodel "backend/internal/domains/identity/model"

	"gorm.io/gorm"
)

// UserRecoveryCodeRepository 负责恢复码的生成、消费和轮换。
type UserRecoveryCodeRepository interface {
	ReplaceForFactor(factorID string, codes []*authmodel.UserRecoveryCode) error
	ConsumeByHash(factorID string, codeHash string, at time.Time) (bool, error)
	CountUnusedByFactorID(factorID string) (int64, error)
}

type userRecoveryCodeRepository struct {
	dbClient *gorm.DB
}

func NewUserRecoveryCodeRepository(dbClient *gorm.DB) UserRecoveryCodeRepository {
	return &userRecoveryCodeRepository{dbClient: dbClient}
}

func (r *userRecoveryCodeRepository) ReplaceForFactor(factorID string, codes []*authmodel.UserRecoveryCode) error {
	return r.dbClient.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("factor_id = ?", factorID).Delete(&authmodel.UserRecoveryCode{}).Error; err != nil {
			return err
		}
		if len(codes) == 0 {
			return nil
		}
		return tx.Create(&codes).Error
	})
}

func (r *userRecoveryCodeRepository) ConsumeByHash(factorID string, codeHash string, at time.Time) (bool, error) {
	updates := map[string]any{
		"used_at":    at,
		"updated_at": at,
	}
	result := r.dbClient.Model(&authmodel.UserRecoveryCode{}).
		Where("factor_id = ? AND code_hash = ? AND used_at IS NULL", factorID, codeHash).
		Updates(updates)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return false, nil
		}
		return false, result.Error
	}
	return result.RowsAffected > 0, nil
}

func (r *userRecoveryCodeRepository) CountUnusedByFactorID(factorID string) (int64, error) {
	var count int64
	err := r.dbClient.Model(&authmodel.UserRecoveryCode{}).
		Where("factor_id = ? AND used_at IS NULL", factorID).
		Count(&count).Error
	return count, err
}

