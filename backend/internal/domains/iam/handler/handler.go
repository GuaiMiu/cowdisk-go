package handler

import "backend/internal/domains/iam/service"

// Handler handles admin HTTP endpoints.
type Handler struct {
	userService service.UserService
	roleService service.RoleService
	menuService service.MenuService
}

func NewHandler(userService service.UserService, roleService service.RoleService, menuService service.MenuService) *Handler {
	return &Handler{
		userService: userService,
		roleService: roleService,
		menuService: menuService,
	}
}

