package repository

import (
	"errors"
	"strings"

	adminmodel "backend/internal/domains/iam/model"
	authmodel "backend/internal/domains/identity/model"
	identitymodel "backend/internal/domains/identity/model"

	"gorm.io/gorm"
)

// UserManageRepository 提供后台用户管理数据访问。
type UserManageRepository interface {
	List(query adminmodel.UserListFilter) ([]identitymodel.User, int64, error)
	GetByID(id uint64) (*identitymodel.User, error)
	ExistsByUsername(username string, excludeID uint64) (bool, error)
	ExistsByEmail(email string, excludeID uint64) (bool, error)
	Create(user *identitymodel.User, roleIDs []uint64) error
	Update(user *identitymodel.User, roleIDs []uint64) error
	Delete(id uint64) error
	DeleteBatch(ids []uint64) error
	UpdateStatusBatch(ids []uint64, status int8) error
	ListRoleIDs(userID uint64) ([]uint64, error)
}

type userManageRepository struct {
	dbClient *gorm.DB
}

func NewUserManageRepository(dbClient *gorm.DB) UserManageRepository {
	return &userManageRepository{dbClient: dbClient}
}

func (r *userManageRepository) List(query adminmodel.UserListFilter) ([]identitymodel.User, int64, error) {
	var users []identitymodel.User
	db := r.dbClient.Model(&identitymodel.User{})
	if query.Status != nil {
		db = db.Where("status = ?", *query.Status)
	}
	if query.IsSuperuser != nil {
		db = db.Where("is_superuser = ?", *query.IsSuperuser)
	}
	if keyword := strings.TrimSpace(query.Keyword); keyword != "" {
		like := "%" + keyword + "%"
		db = db.Where("(username LIKE ? OR nickname LIKE ? OR email LIKE ?)", like, like, like)
	}
	if query.CreatedFrom != nil {
		db = db.Where("created_at >= ?", *query.CreatedFrom)
	}
	if query.CreatedTo != nil {
		db = db.Where("created_at < ?", *query.CreatedTo)
	}
	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	// 用户列表按创建时间倒序返回，便于后台查看最新数据。
	err := db.Order("created_at DESC, id DESC").Offset(query.Offset()).Limit(query.Limit()).Find(&users).Error
	return users, total, err
}

func (r *userManageRepository) GetByID(id uint64) (*identitymodel.User, error) {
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

func (r *userManageRepository) ExistsByUsername(username string, excludeID uint64) (bool, error) {
	var count int64
	query := r.dbClient.Model(&identitymodel.User{}).Where("username = ?", username)
	if excludeID > 0 {
		query = query.Where("id <> ?", excludeID)
	}
	if err := query.Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *userManageRepository) ExistsByEmail(email string, excludeID uint64) (bool, error) {
	var count int64
	query := r.dbClient.Model(&identitymodel.User{}).Where("email = ?", email)
	if excludeID > 0 {
		query = query.Where("id <> ?", excludeID)
	}
	if err := query.Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *userManageRepository) Create(user *identitymodel.User, roleIDs []uint64) error {
	// 创建用户和写入角色绑定要在同一事务里完成。
	return r.dbClient.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(user).Error; err != nil {
			return err
		}
		return replaceUserRoles(tx, user.ID, roleIDs)
	})
}

func (r *userManageRepository) Update(user *identitymodel.User, roleIDs []uint64) error {
	return r.dbClient.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&identitymodel.User{}).Where("id = ?", user.ID).Updates(map[string]interface{}{
			"username":      user.Username,
			"email":         user.Email,
			"password_hash": user.PasswordHash,
			"nickname":      user.Nickname,
			"status":        user.Status,
			"is_superuser":  user.IsSuperuser,
			"total_space":   user.TotalSpace,
			"used_space":    user.UsedSpace,
			"avatar_path":   user.AvatarPath,
			"updated_by":    user.UpdatedBy,
		}).Error; err != nil {
			return err
		}
		return replaceUserRoles(tx, user.ID, roleIDs)
	})
}

func (r *userManageRepository) Delete(id uint64) error {
	return r.DeleteBatch([]uint64{id})
}

func (r *userManageRepository) DeleteBatch(ids []uint64) error {
	return r.dbClient.Transaction(func(tx *gorm.DB) error {
		// 批量删除前统一清理关联关系，保证用户、角色、会话数据一致。
		if err := tx.Where("user_id IN ?", ids).Delete(&adminmodel.UserRole{}).Error; err != nil {
			return err
		}
		if err := tx.Where("user_id IN ?", ids).Delete(&authmodel.Session{}).Error; err != nil {
			return err
		}
		return tx.Delete(&identitymodel.User{}, ids).Error
	})
}

func (r *userManageRepository) UpdateStatusBatch(ids []uint64, status int8) error {
	return r.dbClient.Model(&identitymodel.User{}).Where("id IN ?", ids).Update("status", status).Error
}

func (r *userManageRepository) ListRoleIDs(userID uint64) ([]uint64, error) {
	var roleIDs []uint64
	err := r.dbClient.Model(&adminmodel.UserRole{}).Where("user_id = ?", userID).Order("role_id ASC").Pluck("role_id", &roleIDs).Error
	return roleIDs, err
}

func replaceUserRoles(tx *gorm.DB, userID uint64, roleIDs []uint64) error {
	if err := tx.Where("user_id = ?", userID).Delete(&adminmodel.UserRole{}).Error; err != nil {
		return err
	}
	if len(roleIDs) == 0 {
		return nil
	}
	userRoles := make([]adminmodel.UserRole, 0, len(roleIDs))
	for _, roleID := range roleIDs {
		userRoles = append(userRoles, adminmodel.UserRole{UserID: userID, RoleID: roleID})
	}
	return tx.Create(&userRoles).Error
}
