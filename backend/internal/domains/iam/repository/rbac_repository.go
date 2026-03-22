package repository

import (
	"fmt"
	"strings"

	adminmodel "backend/internal/domains/iam/model"
	"backend/internal/pkg/dbname"

	"gorm.io/gorm"
)

const (
	// DefaultAdminRoleID 表示管理员角色。
	DefaultAdminRoleID uint64 = 1
	// DefaultUserRoleID 表示普通用户角色。
	DefaultUserRoleID uint64 = 2
)

// Repository 提供 RBAC 读取和分配能力。
type Repository interface {
	AssignRole(userID uint64, roleID uint64) error
	ListGrantPatternsByUserID(userID uint64) ([]string, error)
	ListRoleNamesByUserID(userID uint64) ([]string, error)
	ListMenuNodesByUserID(userID uint64) ([]adminmodel.Menu, error)
	ListAllMenuNodes() ([]adminmodel.Menu, error)
}

type rbacRepository struct {
	dbClient *gorm.DB
}

func NewRepository(dbClient *gorm.DB) Repository {
	return &rbacRepository{dbClient: dbClient}
}

func (r *rbacRepository) AssignRole(userID uint64, roleID uint64) error {
	// 默认角色分配使用幂等写入，避免重复插入用户角色。
	return r.dbClient.FirstOrCreate(&adminmodel.UserRole{}, adminmodel.UserRole{
		UserID: userID,
		RoleID: roleID,
	}).Error
}

func (r *rbacRepository) ListGrantPatternsByUserID(userID uint64) ([]string, error) {
	var grants []string
	roleTable := dbname.Table("roles")
	userRoleTable := dbname.Table("user_roles")
	menuTable := dbname.Table("menus")
	roleMenuTable := dbname.Table("role_menus")

	// 先读取角色自带的通配权限。
	var rolePatterns []string
	if err := r.dbClient.Model(&adminmodel.Role{}).
		Distinct(fmt.Sprintf("%s.permission_char", roleTable)).
		Joins(fmt.Sprintf("JOIN %s ON %s.role_id = %s.id", userRoleTable, userRoleTable, roleTable)).
		Where(fmt.Sprintf("%s.user_id = ? AND %s.status = 1 AND %s.permission_char <> ''", userRoleTable, roleTable, roleTable), userID).
		Pluck(fmt.Sprintf("%s.permission_char", roleTable), &rolePatterns).Error; err != nil {
		return nil, err
	}
	grants = append(grants, rolePatterns...)

	// 再读取角色关联菜单上的精确权限。
	var menuPatterns []string
	if err := r.dbClient.Model(&adminmodel.Menu{}).
		Distinct(fmt.Sprintf("%s.permission_char", menuTable)).
		Joins(fmt.Sprintf("JOIN %s ON %s.menu_id = %s.id", roleMenuTable, roleMenuTable, menuTable)).
		Joins(fmt.Sprintf("JOIN %s ON %s.id = %s.role_id", roleTable, roleTable, roleMenuTable)).
		Joins(fmt.Sprintf("JOIN %s ON %s.role_id = %s.id", userRoleTable, userRoleTable, roleTable)).
		Where(fmt.Sprintf("%s.user_id = ? AND %s.status = 1 AND %s.status = 1 AND %s.permission_char <> ''", userRoleTable, roleTable, menuTable, menuTable), userID).
		Pluck(fmt.Sprintf("%s.permission_char", menuTable), &menuPatterns).Error; err != nil {
		return nil, err
	}
	grants = append(grants, menuPatterns...)

	// 去重后返回，避免重复权限影响判断。
	seen := make(map[string]struct{}, len(grants))
	result := make([]string, 0, len(grants))
	for _, grant := range grants {
		grant = strings.TrimSpace(grant)
		if grant == "" {
			continue
		}
		if _, ok := seen[grant]; ok {
			continue
		}
		seen[grant] = struct{}{}
		result = append(result, grant)
	}
	return result, nil
}

func (r *rbacRepository) ListRoleNamesByUserID(userID uint64) ([]string, error) {
	roleTable := dbname.Table("roles")
	userRoleTable := dbname.Table("user_roles")

	var roleNames []string
	// 个人中心直接读取生效中的角色名称，避免前端再把权限码兜成假角色。
	if err := r.dbClient.Model(&adminmodel.Role{}).
		Distinct(fmt.Sprintf("%s.name", roleTable)).
		Joins(fmt.Sprintf("JOIN %s ON %s.role_id = %s.id", userRoleTable, userRoleTable, roleTable)).
		Where(fmt.Sprintf("%s.user_id = ? AND %s.status = 1", userRoleTable, roleTable), userID).
		Order(fmt.Sprintf("%s.id ASC", roleTable)).
		Pluck(fmt.Sprintf("%s.name", roleTable), &roleNames).Error; err != nil {
		return nil, err
	}
	return roleNames, nil
}

func (r *rbacRepository) ListMenuNodesByUserID(userID uint64) ([]adminmodel.Menu, error) {
	menuTable := dbname.Table("menus")
	roleTable := dbname.Table("roles")
	userRoleTable := dbname.Table("user_roles")
	roleMenuTable := dbname.Table("role_menus")

	var menus []adminmodel.Menu
	// 只返回目录和页面节点，按钮权限继续通过 permissions 接口消费。
	err := r.dbClient.Model(&adminmodel.Menu{}).
		Distinct(fmt.Sprintf("%s.*", menuTable)).
		Joins(fmt.Sprintf("JOIN %s ON %s.menu_id = %s.id", roleMenuTable, roleMenuTable, menuTable)).
		Joins(fmt.Sprintf("JOIN %s ON %s.id = %s.role_id", roleTable, roleTable, roleMenuTable)).
		Joins(fmt.Sprintf("JOIN %s ON %s.role_id = %s.id", userRoleTable, userRoleTable, roleTable)).
		Where(fmt.Sprintf("%s.user_id = ? AND %s.status = 1 AND %s.status = 1 AND %s.type IN (?, ?)", userRoleTable, roleTable, menuTable, menuTable), userID, adminmodel.MenuTypeCatalog, adminmodel.MenuTypePage).
		Order(fmt.Sprintf("%s.sort ASC, %s.id ASC", menuTable, menuTable)).
		Find(&menus).Error
	return menus, err
}

func (r *rbacRepository) ListAllMenuNodes() ([]adminmodel.Menu, error) {
	var menus []adminmodel.Menu
	// 超级管理员直接读取全部可见菜单节点。
	err := r.dbClient.Model(&adminmodel.Menu{}).
		Where("status = ? AND type IN (?, ?)", 1, adminmodel.MenuTypeCatalog, adminmodel.MenuTypePage).
		Order("sort ASC, id ASC").
		Find(&menus).Error
	return menus, err
}
