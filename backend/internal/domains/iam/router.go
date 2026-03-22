package iam

import (
	"github.com/gin-gonic/gin"

	"backend/internal/domains/iam/handler"
)

func RegisterRoutes(v1 *gin.RouterGroup, h *handler.Handler, authn gin.HandlerFunc, authorize func(permission string) gin.HandlerFunc) {
	admin := v1.Group("/admin")
	admin.Use(authn)
	registerUserRoutes(admin, h, authorize)
	registerRoleRoutes(admin, h, authorize)
	registerMenuRoutes(admin, h, authorize)
}

func registerUserRoutes(group *gin.RouterGroup, h *handler.Handler, authorize func(permission string) gin.HandlerFunc) {
	group.DELETE("/users", authorize("system:user:delete"), h.BatchDeleteUsers)
	group.GET("/users", authorize("system:user:list"), h.ListUsers)
	group.PATCH("/users/status", authorize("system:user:update"), h.BatchUpdateUsersStatus)
	group.GET("/users/:id", authorize("system:user:read"), h.GetUser)
	group.POST("/users", authorize("system:user:create"), h.CreateUser)
	group.PUT("/users/:id", authorize("system:user:update"), h.UpdateUser)
	group.DELETE("/users/:id", authorize("system:user:delete"), h.DeleteUser)
}

func registerRoleRoutes(group *gin.RouterGroup, h *handler.Handler, authorize func(permission string) gin.HandlerFunc) {
	group.DELETE("/roles", authorize("system:role:delete"), h.BatchDeleteRoles)
	group.GET("/roles", authorize("system:role:list"), h.ListRoles)
	group.PATCH("/roles/status", authorize("system:role:update"), h.BatchUpdateRolesStatus)
	group.GET("/roles/:id", authorize("system:role:read"), h.GetRole)
	group.POST("/roles", authorize("system:role:create"), h.CreateRole)
	group.PUT("/roles/:id", authorize("system:role:update"), h.UpdateRole)
	group.DELETE("/roles/:id", authorize("system:role:delete"), h.DeleteRole)
}

func registerMenuRoutes(group *gin.RouterGroup, h *handler.Handler, authorize func(permission string) gin.HandlerFunc) {
	group.DELETE("/menus", authorize("system:menu:delete"), h.BatchDeleteMenus)
	group.GET("/menus", authorize("system:menu:list"), h.ListMenus)
	group.PATCH("/menus/status", authorize("system:menu:update"), h.BatchUpdateMenusStatus)
	group.GET("/menus/:id", authorize("system:menu:read"), h.GetMenu)
	group.POST("/menus", authorize("system:menu:create"), h.CreateMenu)
	group.PUT("/menus/:id", authorize("system:menu:update"), h.UpdateMenu)
	group.DELETE("/menus/:id", authorize("system:menu:delete"), h.DeleteMenu)
}

