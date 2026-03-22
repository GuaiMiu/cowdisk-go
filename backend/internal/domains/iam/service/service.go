package service

import (
	"backend/internal/domains/iam/dto"
	adminrepo "backend/internal/domains/iam/repository"
)

// UserService 提供后台用户管理能力。
type UserService interface {
	ListUsers(query dto.UserListQuery) (dto.UserListPage, error)
	GetUser(id uint64) (dto.UserItem, error)
	CreateUser(req dto.CreateUserRequest, operatorID uint64) (dto.UserItem, error)
	UpdateUser(id uint64, req dto.UpdateUserRequest, operatorID uint64) (dto.UserItem, error)
	DeleteUser(id uint64) error
	DeleteUsers(ids []uint64) (int, error)
	UpdateUsersStatus(ids []uint64, status int8) (int, error)
}

// RoleService 提供后台角色管理能力。
type RoleService interface {
	ListRoles(query dto.RoleListQuery) (dto.RoleListPage, error)
	GetRole(id uint64) (dto.RoleItem, error)
	CreateRole(req dto.CreateRoleRequest) (dto.RoleItem, error)
	UpdateRole(id uint64, req dto.UpdateRoleRequest) (dto.RoleItem, error)
	DeleteRole(id uint64) error
	DeleteRoles(ids []uint64) (int, error)
	UpdateRolesStatus(ids []uint64, status int8) (int, error)
}

// MenuService 提供后台菜单管理能力。
type MenuService interface {
	ListMenus(query dto.MenuListQuery) (dto.MenuListPage, error)
	GetMenu(id uint64) (dto.MenuItem, error)
	CreateMenu(req dto.CreateMenuRequest) (dto.MenuItem, error)
	UpdateMenu(id uint64, req dto.UpdateMenuRequest) (dto.MenuItem, error)
	DeleteMenu(id uint64) error
	DeleteMenus(ids []uint64) (int, error)
	UpdateMenusStatus(ids []uint64, status int8) (int, error)
}

type adminService struct {
	userRepo adminrepo.UserManageRepository
	roleRepo adminrepo.RoleManageRepository
	menuRepo adminrepo.MenuManageRepository
}

// NewAdminService 创建后台管理默认实现。
func NewAdminService(userRepo adminrepo.UserManageRepository, roleRepo adminrepo.RoleManageRepository, menuRepo adminrepo.MenuManageRepository) *adminService {
	return &adminService{
		userRepo: userRepo,
		roleRepo: roleRepo,
		menuRepo: menuRepo,
	}
}

