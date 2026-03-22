package repository

import (
	"errors"
	"strings"

	adminmodel "backend/internal/domains/iam/model"

	"gorm.io/gorm"
)

// MenuManageRepository 提供后台菜单管理数据访问。
type MenuManageRepository interface {
	List(query adminmodel.MenuListFilter) ([]adminmodel.Menu, int64, error)
	GetByID(id uint64) (*adminmodel.Menu, error)
	ExistsByRouteName(routeName string, excludeID uint64) (bool, error)
	ExistsByPermission(permission string, excludeID uint64) (bool, error)
	Create(menu *adminmodel.Menu) error
	Update(menu *adminmodel.Menu) error
	Delete(id uint64) error
	DeleteBatch(ids []uint64) error
	UpdateStatusBatch(ids []uint64, status int8) error
	HasChildren(id uint64) (bool, error)
	HasChildrenOutsideBatch(ids []uint64) (bool, error)
}

type menuManageRepository struct {
	dbClient *gorm.DB
}

func NewMenuManageRepository(dbClient *gorm.DB) MenuManageRepository {
	return &menuManageRepository{dbClient: dbClient}
}

func (r *menuManageRepository) List(query adminmodel.MenuListFilter) ([]adminmodel.Menu, int64, error) {
	var menus []adminmodel.Menu
	db := r.dbClient.Model(&adminmodel.Menu{})
	if query.Status != nil {
		db = db.Where("status = ?", *query.Status)
	}
	if query.Type != nil {
		db = db.Where("type = ?", *query.Type)
	}
	if query.ParentID != nil {
		db = db.Where("parent_id = ?", *query.ParentID)
	}
	if category := strings.TrimSpace(query.Category); category != "" {
		db = db.Where("category = ?", category)
	}
	if keyword := strings.TrimSpace(query.Keyword); keyword != "" {
		like := "%" + keyword + "%"
		db = db.Where("(name LIKE ? OR route_name LIKE ? OR permission_char LIKE ?)", like, like, like)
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
	err := db.Order("parent_id ASC, sort ASC, id ASC").Offset(query.Offset()).Limit(query.Limit()).Find(&menus).Error
	return menus, total, err
}

func (r *menuManageRepository) GetByID(id uint64) (*adminmodel.Menu, error) {
	var menu adminmodel.Menu
	err := r.dbClient.First(&menu, id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &menu, nil
}

func (r *menuManageRepository) ExistsByRouteName(routeName string, excludeID uint64) (bool, error) {
	if routeName == "" {
		return false, nil
	}
	var count int64
	query := r.dbClient.Model(&adminmodel.Menu{}).Where("route_name = ?", routeName)
	if excludeID > 0 {
		query = query.Where("id <> ?", excludeID)
	}
	if err := query.Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *menuManageRepository) ExistsByPermission(permission string, excludeID uint64) (bool, error) {
	if permission == "" {
		return false, nil
	}
	var count int64
	query := r.dbClient.Model(&adminmodel.Menu{}).Where("permission_char = ?", permission)
	if excludeID > 0 {
		query = query.Where("id <> ?", excludeID)
	}
	if err := query.Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *menuManageRepository) Create(menu *adminmodel.Menu) error {
	return r.dbClient.Create(menu).Error
}

func (r *menuManageRepository) Update(menu *adminmodel.Menu) error {
	return r.dbClient.Model(&adminmodel.Menu{}).Where("id = ?", menu.ID).Updates(map[string]interface{}{
		"parent_id":       menu.ParentID,
		"name":            menu.Name,
		"type":            menu.Type,
		"route_name":      menu.RouteName,
		"router_path":     menu.RouterPath,
		"component_path":  menu.ComponentPath,
		"icon":            menu.Icon,
		"redirect":        menu.Redirect,
		"permission_char": menu.PermissionChar,
		"category":        menu.Category,
		"sort":            menu.Sort,
		"keep_alive":      menu.KeepAlive,
		"status":          menu.Status,
		"description":     menu.Description,
	}).Error
}

func (r *menuManageRepository) Delete(id uint64) error {
	return r.DeleteBatch([]uint64{id})
}

func (r *menuManageRepository) DeleteBatch(ids []uint64) error {
	return r.dbClient.Transaction(func(tx *gorm.DB) error {
		// 批量删除菜单前同步移除角色菜单关系，避免悬挂权限节点。
		if err := tx.Where("menu_id IN ?", ids).Delete(&adminmodel.RoleMenu{}).Error; err != nil {
			return err
		}
		return tx.Delete(&adminmodel.Menu{}, ids).Error
	})
}

func (r *menuManageRepository) UpdateStatusBatch(ids []uint64, status int8) error {
	return r.dbClient.Model(&adminmodel.Menu{}).Where("id IN ?", ids).Update("status", status).Error
}

func (r *menuManageRepository) HasChildren(id uint64) (bool, error) {
	var count int64
	if err := r.dbClient.Model(&adminmodel.Menu{}).Where("parent_id = ?", id).Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *menuManageRepository) HasChildrenOutsideBatch(ids []uint64) (bool, error) {
	var count int64
	// 只要待删菜单仍有未包含在本次批量中的子节点，就阻止删除，避免留下悬挂树结构。
	if err := r.dbClient.Model(&adminmodel.Menu{}).
		Where("parent_id IN ?", ids).
		Where("id NOT IN ?", ids).
		Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}
