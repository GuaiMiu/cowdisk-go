package system

import (
	"github.com/gin-gonic/gin"

	"backend/internal/domains/system/handler"
)

func RegisterRoutes(v1 *gin.RouterGroup, h *handler.Handler, authn gin.HandlerFunc, authorize func(permission string) gin.HandlerFunc) {
	system := v1.Group("/system")
	system.Use(authn)
	{
		system.GET("/info", authorize("system:info:read"), h.Info)
		system.GET("/config", authorize("system:config:read"), h.Config)
		system.PATCH("/config/storage", authorize("system:config:update_storage"), h.UpdateStorageConfig)
		system.PATCH("/config/security", authorize("system:config:update_security"), h.UpdateSecurityConfig)
		system.PATCH("/config/upload", authorize("system:config:update_upload"), h.UpdateUploadConfig)
		system.PATCH("/config/site-display", authorize("system:config:update_site_display"), h.UpdateSiteDisplayConfig)
	}
}
