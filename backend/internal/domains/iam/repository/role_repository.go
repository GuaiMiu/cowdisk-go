package repository

import (
	"errors"
	"strings"

	adminmodel "backend/internal/domains/iam/model"

	"gorm.io/gorm"
)

// RoleManageRepository 提供后台角色管理数据访问。
type RoleManageRepository interface {
	List(query adminmodel.RoleListFilter) ([]adminmodel.Role, int64, error)
	GetByID(id uint64) (*adminmodel.Role, error)
	ExistsByName(name string, excludeID uint64) (bool, error)
	Create(role *adminmodel.Role, menuIDs []uint64) error
	Update(role *adminmodel.Role, menuIDs []uint64) error
	Delete(id uint64) error
	DeleteBatch(ids []uint64) error
	UpdateStatusBatch(ids []uint64, status int8) error
	ListMenuIDs(roleID uint64) ([]uint64, error)
}

type roleManageRepository struct {
	dbClient *gorm.DB
}

func NewRoleManageRepository(dbClient *gorm.DB) RoleManageRepository {
	return &roleManageRepository{dbClient: dbClient}
}

func (r *roleManageRepository) List(query adminmodel.RoleListFilter) ([]adminmodel.Role, int64, error) {
	var roles []adminmodel.Role
	db := r.dbClient.Model(&adminmodel.Role{})
	if query.Status != nil {
		db = db.Where("status = ?", *query.Status)
	}
	if keyword := strings.TrimSpace(query.Keyword); keyword != "" {
		like := "%" + keyword + "%"
		db = db.Where("(name LIKE ? OR description LIKE ?)", like, like)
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
	err := db.Order("id ASC").Offset(query.Offset()).Limit(query.Limit()).Find(&roles).Error
	return roles, total, err
}

func (r *roleManageRepository) GetByID(id uint64) (*adminmodel.Role, error) {
	var role adminmodel.Role
	err := r.dbClient.First(&role, id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &role, nil
}

func (r *roleManageRepository) ExistsByName(name string, excludeID uint64) (bool, error) {
	var count int64
	query := r.dbClient.Model(&adminmodel.Role{}).Where("name = ?", name)
	if excludeID > 0 {
		query = query.Where("id <> ?", excludeID)
	}
	if err := query.Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *roleManageRepository) Create(role *adminmodel.Role, menuIDs []uint64) error {
	return r.dbClient.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(role).Error; err != nil {
			return err
		}
		return replaceRoleMenus(tx, role.ID, menuIDs)
	})
}

func (r *roleManageRepository) Update(role *adminmodel.Role, menuIDs []uint64) error {
	return r.dbClient.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&adminmodel.Role{}).Where("id = ?", role.ID).Updates(map[string]interface{}{
			"name":            role.Name,
			"permission_char": role.PermissionChar,
			"status":          role.Status,
			"description":     role.Description,
		}).Error; err != nil {
			return err
		}
		return replaceRoleMenus(tx, role.ID, menuIDs)
	})
}

func (r *roleManageRepository) Delete(id uint64) error {
	return r.DeleteBatch([]uint64{id})
}

func (r *roleManageRepository) DeleteBatch(ids []uint64) error {
	return r.dbClient.Transaction(func(tx *gorm.DB) error {
		// 批量删除角色时同步清理关联关系，避免悬挂授权。
		if err := tx.Where("role_id IN ?", ids).Delete(&adminmodel.RoleMenu{}).Error; err != nil {
			return err
		}
		if err := tx.Where("role_id IN ?", ids).Delete(&adminmodel.UserRole{}).Error; err != nil {
			return err
		}
		return tx.Delete(&adminmodel.Role{}, ids).Error
	})
}

func (r *roleManageRepository) UpdateStatusBatch(ids []uint64, status int8) error {
	return r.dbClient.Model(&adminmodel.Role{}).Where("id IN ?", ids).Update("status", status).Error
}

func (r *roleManageRepository) ListMenuIDs(roleID uint64) ([]uint64, error) {
	var menuIDs []uint64
	err := r.dbClient.Model(&adminmodel.RoleMenu{}).Where("role_id = ?", roleID).Order("menu_id ASC").Pluck("menu_id", &menuIDs).Error
	return menuIDs, err
}

func replaceRoleMenus(tx *gorm.DB, roleID uint64, menuIDs []uint64) error {
	if err := tx.Where("role_id = ?", roleID).Delete(&adminmodel.RoleMenu{}).Error; err != nil {
		return err
	}
	if len(menuIDs) == 0 {
		return nil
	}
	roleMenus := make([]adminmodel.RoleMenu, 0, len(menuIDs))
	for _, menuID := range menuIDs {
		roleMenus = append(roleMenus, adminmodel.RoleMenu{RoleID: roleID, MenuID: menuID})
	}
	return tx.Create(&roleMenus).Error
}
