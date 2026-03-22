package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"backend/internal/domains/identity/dto"
	"backend/internal/errs"
	"backend/internal/response"
)

// Logout godoc
// @Summary 退出登录
// @Description 注销当前访问令牌对应的会话。
// @Tags Auth
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} dto.LogoutResponseBody
// @Failure 401 {object} response.ErrorBody
// @Failure 404 {object} response.ErrorBody
// @Failure 500 {object} response.ErrorBody
// @Router /auth/logout [post]
func (h *Handler) Logout(c *gin.Context) {
	userID, sessionID, ok := mustAuthContext(c)
	if !ok {
		return
	}

	if err := h.profileService.Logout(userID, sessionID); err != nil {
		h.failServiceError(c, err, "logout failed")
		return
	}
	response.Success(c, gin.H{"logged_out": true})
}

// Me godoc
// @Summary 获取当前用户
// @Description 返回当前登录用户的基础信息。
// @Tags Auth
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} dto.EmailSecurityResponseBody
// @Failure 401 {object} response.ErrorBody
// @Failure 500 {object} response.ErrorBody
// @Router /auth/me [get]
func (h *Handler) Me(c *gin.Context) {
	userID, _, ok := mustAuthContext(c)
	if !ok {
		return
	}

	user, err := h.profileService.Me(userID)
	if err != nil {
		h.failServiceError(c, err, "get current user failed")
		return
	}
	response.Success(c, user)
}

// UpdateProfile godoc
// @Summary 更新个人资料
// @Description 更新当前登录用户的昵称和邮箱地址。
// @Tags Auth
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body dto.UpdateProfileRequest true "个人资料更新请求"
// @Success 200 {object} dto.UserResponse
// @Failure 400 {object} response.ErrorBody
// @Failure 401 {object} response.ErrorBody
// @Failure 500 {object} response.ErrorBody
// @Router /auth/profile [patch]
func (h *Handler) UpdateProfile(c *gin.Context) {
	userID, _, ok := mustAuthContext(c)
	if !ok {
		return
	}

	var req dto.UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, errs.CodeInvalidParams, resolveAuthBindError(err))
		return
	}

	data, err := h.profileService.UpdateProfile(userID, req)
	if err != nil {
		h.failServiceError(c, err, "update profile failed")
		return
	}
	response.Success(c, data)
}

// Bootstrap godoc
// @Summary 获取认证初始化上下文
// @Description 一次返回当前用户、权限、菜单和偏好设置，供后台首次加载使用。
// @Tags Auth
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} dto.BootstrapResponseBody
// @Failure 401 {object} response.ErrorBody
// @Failure 500 {object} response.ErrorBody
// @Router /auth/bootstrap [get]
func (h *Handler) Bootstrap(c *gin.Context) {
	userID, _, ok := mustAuthContext(c)
	if !ok {
		return
	}

	data, err := h.profileService.Bootstrap(userID)
	if err != nil {
		h.failServiceError(c, err, "get auth bootstrap failed")
		return
	}
	response.Success(c, data)
}

// Preferences godoc
// @Summary 获取个人偏好设置
// @Description 返回当前用户的账号级偏好配置，例如时区、列表密度和默认首页。
// @Tags Auth
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} dto.UserPreferencesResponseBody
// @Failure 401 {object} response.ErrorBody
// @Failure 500 {object} response.ErrorBody
// @Router /auth/preferences [get]
func (h *Handler) Preferences(c *gin.Context) {
	userID, _, ok := mustAuthContext(c)
	if !ok {
		return
	}
	data, err := h.profileService.GetUserPreferences(userID)
	if err != nil {
		h.failServiceError(c, err, "get user preferences failed")
		return
	}
	response.Success(c, data)
}

// UpdatePreferences godoc
// @Summary 更新个人偏好设置
// @Description 更新当前用户的账号级偏好配置，例如时区、列表密度和默认首页。
// @Tags Auth
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body dto.UpdateUserPreferencesRequest true "偏好设置更新请求"
// @Success 200 {object} dto.UserPreferencesResponseBody
// @Failure 400 {object} response.ErrorBody
// @Failure 401 {object} response.ErrorBody
// @Failure 500 {object} response.ErrorBody
// @Router /auth/preferences [patch]
func (h *Handler) UpdatePreferences(c *gin.Context) {
	userID, _, ok := mustAuthContext(c)
	if !ok {
		return
	}
	var req dto.UpdateUserPreferencesRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, errs.CodeInvalidParams, resolveAuthBindError(err))
		return
	}
	data, err := h.profileService.UpdateUserPreferences(userID, req)
	if err != nil {
		h.failServiceError(c, err, "update user preferences failed")
		return
	}
	response.Success(c, data)
}

// Permissions godoc
// @Summary 获取当前权限
// @Description 返回当前用户拥有的权限编码列表。
// @Tags Auth
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} dto.PermissionsResponseBody
// @Failure 401 {object} response.ErrorBody
// @Failure 500 {object} response.ErrorBody
// @Router /auth/permissions [get]
func (h *Handler) Permissions(c *gin.Context) {
	userID, _, ok := mustAuthContext(c)
	if !ok {
		return
	}

	permissions, err := h.profileService.Permissions(userID)
	if err != nil {
		h.failServiceError(c, err, "get current permissions failed")
		return
	}
	response.Success(c, permissions)
}

// Menus godoc
// @Summary 获取当前菜单
// @Description 返回当前用户可见的菜单树。
// @Tags Auth
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} dto.MenusResponseBody
// @Failure 401 {object} response.ErrorBody
// @Failure 500 {object} response.ErrorBody
// @Router /auth/menus [get]
func (h *Handler) Menus(c *gin.Context) {
	userID, _, ok := mustAuthContext(c)
	if !ok {
		return
	}

	menus, err := h.profileService.Menus(userID)
	if err != nil {
		h.failServiceError(c, err, "get current menus failed")
		return
	}
	response.Success(c, menus)
}

// ChangePassword godoc
// @Summary 修改密码
// @Description 校验旧密码后更新当前用户密码。
// @Tags Auth
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body dto.ChangePasswordRequest true "修改密码请求"
// @Success 200 {object} dto.ChangePasswordResponseBody
// @Failure 400 {object} response.ErrorBody
// @Failure 401 {object} response.ErrorBody
// @Failure 500 {object} response.ErrorBody
// @Router /auth/password/change [post]
func (h *Handler) ChangePassword(c *gin.Context) {
	userID, _, ok := mustAuthContext(c)
	if !ok {
		return
	}

	var req dto.ChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, errs.CodeInvalidParams, resolveAuthBindError(err))
		return
	}

	if err := h.profileService.ChangePassword(userID, req); err != nil {
		h.failServiceError(c, err, "change password failed")
		return
	}
	response.Success(c, gin.H{"changed": true})
}

// Sessions godoc
// @Summary 获取当前会话列表
// @Description 返回当前用户所有有效会话，并标记当前会话。
// @Tags Auth
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} dto.SessionsResponseBody
// @Failure 401 {object} response.ErrorBody
// @Failure 500 {object} response.ErrorBody
// @Router /auth/sessions [get]
func (h *Handler) Sessions(c *gin.Context) {
	userID, sessionID, ok := mustAuthContext(c)
	if !ok {
		return
	}

	sessions, err := h.profileService.ListSessions(userID, sessionID)
	if err != nil {
		h.failServiceError(c, err, "list sessions failed")
		return
	}
	response.Success(c, sessions)
}

// KickSession godoc
// @Summary 踢出指定会话
// @Description 注销当前用户的指定会话，但不能踢出当前会话。
// @Tags Auth
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param sessionID path string true "会话 ID"
// @Success 200 {object} dto.KickSessionResponseBody
// @Failure 400 {object} response.ErrorBody
// @Failure 401 {object} response.ErrorBody
// @Failure 404 {object} response.ErrorBody
// @Failure 500 {object} response.ErrorBody
// @Router /auth/sessions/{sessionID} [delete]
func (h *Handler) KickSession(c *gin.Context) {
	userID, currentSessionID, ok := mustAuthContext(c)
	if !ok {
		return
	}

	targetSessionID := c.Param("sessionID")
	if err := h.profileService.KickSession(userID, currentSessionID, targetSessionID); err != nil {
		h.failServiceError(c, err, "kick session failed")
		return
	}
	response.Success(c, gin.H{"revoked": true})
}
