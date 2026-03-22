package handler

import (
	"net/http"

	"backend/internal/domains/system/dto"
	"backend/internal/errs"
	"backend/internal/middleware"
	"backend/internal/response"

	"github.com/gin-gonic/gin"
)

// Config godoc
// @Summary 获取系统配置
// @Description 返回当前系统存储、安全、上传和站点展示配置。
// @Tags System
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} dto.SystemConfigResponse
// @Failure 401 {object} response.ErrorBody
// @Failure 403 {object} response.ErrorBody
// @Failure 500 {object} response.ErrorBody
// @Router /system/config [get]
func (h *Handler) Config(c *gin.Context) {
	data, err := h.configService.GetConfig()
	if err != nil {
		h.failServiceError(c, err, "get system config failed")
		return
	}
	response.Success(c, data)
}

// UpdateStorageConfig godoc
// @Summary 更新存储配置
// @Description 更新默认存储驱动、默认配额和回收策略。
// @Tags System
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body dto.UpdateStorageConfigRequest true "存储配置更新请求"
// @Success 200 {object} dto.StorageConfigVO
// @Failure 400 {object} response.ErrorBody
// @Failure 401 {object} response.ErrorBody
// @Failure 403 {object} response.ErrorBody
// @Failure 500 {object} response.ErrorBody
// @Router /system/config/storage [patch]
func (h *Handler) UpdateStorageConfig(c *gin.Context) {
	operatorID, ok := middleware.CurrentUserID(c)
	if !ok {
		response.Fail(c, http.StatusUnauthorized, errs.CodeInvalidCredentials, "invalid user")
		return
	}
	var req dto.UpdateStorageConfigRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, errs.CodeInvalidParams, resolveSystemBindError(err))
		return
	}
	data, err := h.configService.UpdateStorage(operatorID, req)
	if err != nil {
		h.failServiceError(c, err, "update storage config failed")
		return
	}
	response.Success(c, data)
}

// UpdateSecurityConfig godoc
// @Summary 更新安全配置
// @Description 更新注册策略、密码规则和登录限制。
// @Tags System
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body dto.UpdateSecurityConfigRequest true "安全配置更新请求"
// @Success 200 {object} dto.SecurityConfigVO
// @Failure 400 {object} response.ErrorBody
// @Failure 401 {object} response.ErrorBody
// @Failure 403 {object} response.ErrorBody
// @Failure 500 {object} response.ErrorBody
// @Router /system/config/security [patch]
func (h *Handler) UpdateSecurityConfig(c *gin.Context) {
	operatorID, ok := middleware.CurrentUserID(c)
	if !ok {
		response.Fail(c, http.StatusUnauthorized, errs.CodeInvalidCredentials, "invalid user")
		return
	}
	var req dto.UpdateSecurityConfigRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, errs.CodeInvalidParams, resolveSystemBindError(err))
		return
	}
	data, err := h.configService.UpdateSecurity(operatorID, req)
	if err != nil {
		h.failServiceError(c, err, "update security config failed")
		return
	}
	response.Success(c, data)
}

// UpdateUploadConfig godoc
// @Summary 更新上传配置
// @Description 更新上传大小、分片和扩展名控制策略。
// @Tags System
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body dto.UpdateUploadConfigRequest true "上传配置更新请求"
// @Success 200 {object} dto.UploadConfigVO
// @Failure 400 {object} response.ErrorBody
// @Failure 401 {object} response.ErrorBody
// @Failure 403 {object} response.ErrorBody
// @Failure 500 {object} response.ErrorBody
// @Router /system/config/upload [patch]
func (h *Handler) UpdateUploadConfig(c *gin.Context) {
	operatorID, ok := middleware.CurrentUserID(c)
	if !ok {
		response.Fail(c, http.StatusUnauthorized, errs.CodeInvalidCredentials, "invalid user")
		return
	}
	var req dto.UpdateUploadConfigRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, errs.CodeInvalidParams, resolveSystemBindError(err))
		return
	}
	data, err := h.configService.UpdateUpload(operatorID, req)
	if err != nil {
		h.failServiceError(c, err, "update upload config failed")
		return
	}
	response.Success(c, data)
}

// UpdateSiteDisplayConfig godoc
// @Summary 更新站点展示配置
// @Description 更新站点名称、登录文案和站点展示资源地址。
// @Tags System
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body dto.UpdateSiteDisplayConfigRequest true "站点展示配置更新请求"
// @Success 200 {object} dto.SiteDisplayConfigVO
// @Failure 400 {object} response.ErrorBody
// @Failure 401 {object} response.ErrorBody
// @Failure 403 {object} response.ErrorBody
// @Failure 500 {object} response.ErrorBody
// @Router /system/config/site-display [patch]
func (h *Handler) UpdateSiteDisplayConfig(c *gin.Context) {
	operatorID, ok := middleware.CurrentUserID(c)
	if !ok {
		response.Fail(c, http.StatusUnauthorized, errs.CodeInvalidCredentials, "invalid user")
		return
	}
	var req dto.UpdateSiteDisplayConfigRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, errs.CodeInvalidParams, resolveSystemBindError(err))
		return
	}
	data, err := h.configService.UpdateSiteDisplay(operatorID, req)
	if err != nil {
		h.failServiceError(c, err, "update site display config failed")
		return
	}
	response.Success(c, data)
}
