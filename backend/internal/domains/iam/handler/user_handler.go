package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"backend/internal/errs"
	"backend/internal/domains/iam/dto"
	"backend/internal/response"
)

// ListUsers godoc
// @Summary 获取用户列表
// @Description 返回后台用户列表。
// @Tags Admin-Users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param page query int false "页码" default(1)
// @Param page_size query int false "每页数量" default(20)
// @Param status query int false "状态"
// @Param is_superuser query bool false "是否超级管理员"
// @Param keyword query string false "用户名/昵称/邮箱搜索"
// @Success 200 {object} dto.UserListResponseBody
// @Failure 401 {object} response.ErrorBody
// @Failure 403 {object} response.ErrorBody
// @Failure 500 {object} response.ErrorBody
// @Router /admin/users [get]
func (h *Handler) ListUsers(c *gin.Context) {
	var query dto.UserListQuery
	if !bindListQuery(c, &query) {
		return
	}
	if raw := c.Query("is_superuser"); raw != "" {
		value, err := parseOptionalBool(raw)
		if err != nil {
			response.Fail(c, http.StatusBadRequest, errs.CodeInvalidParams, err.Error())
			return
		}
		query.IsSuperuser = value
	}
	users, err := h.userService.ListUsers(query)
	if err != nil {
		h.failServiceError(c, err, "list users failed")
		return
	}
	response.Success(c, users)
}

// GetUser godoc
// @Summary 获取用户详情
// @Description 按 ID 返回后台用户详情。
// @Tags Admin-Users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "用户 ID"
// @Success 200 {object} dto.UserResponseBody
// @Failure 400 {object} response.ErrorBody
// @Failure 401 {object} response.ErrorBody
// @Failure 403 {object} response.ErrorBody
// @Failure 404 {object} response.ErrorBody
// @Failure 500 {object} response.ErrorBody
// @Router /admin/users/{id} [get]
func (h *Handler) GetUser(c *gin.Context) {
	id, ok := parseUintParam(c, "id")
	if !ok {
		return
	}
	user, err := h.userService.GetUser(id)
	if err != nil {
		h.failServiceError(c, err, "get user failed")
		return
	}
	response.Success(c, user)
}

// CreateUser godoc
// @Summary 创建用户
// @Description 创建后台用户并绑定角色。
// @Tags Admin-Users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body dto.CreateUserRequest true "创建用户请求"
// @Success 200 {object} dto.UserResponseBody
// @Failure 400 {object} response.ErrorBody
// @Failure 401 {object} response.ErrorBody
// @Failure 403 {object} response.ErrorBody
// @Failure 500 {object} response.ErrorBody
// @Router /admin/users [post]
func (h *Handler) CreateUser(c *gin.Context) {
	operatorID, ok := currentOperatorID(c)
	if !ok {
		return
	}
	var req dto.CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, errs.CodeInvalidParams, err.Error())
		return
	}
	user, err := h.userService.CreateUser(req, operatorID)
	if err != nil {
		h.failServiceError(c, err, "create user failed")
		return
	}
	response.Success(c, user)
}

// UpdateUser godoc
// @Summary 更新用户
// @Description 按 ID 更新后台用户信息。
// @Tags Admin-Users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "用户 ID"
// @Param request body dto.UpdateUserRequest true "更新用户请求"
// @Success 200 {object} dto.UserResponseBody
// @Failure 400 {object} response.ErrorBody
// @Failure 401 {object} response.ErrorBody
// @Failure 403 {object} response.ErrorBody
// @Failure 404 {object} response.ErrorBody
// @Failure 500 {object} response.ErrorBody
// @Router /admin/users/{id} [put]
func (h *Handler) UpdateUser(c *gin.Context) {
	id, ok := parseUintParam(c, "id")
	if !ok {
		return
	}
	operatorID, ok := currentOperatorID(c)
	if !ok {
		return
	}
	var req dto.UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, errs.CodeInvalidParams, err.Error())
		return
	}
	user, err := h.userService.UpdateUser(id, req, operatorID)
	if err != nil {
		h.failServiceError(c, err, "update user failed")
		return
	}
	response.Success(c, user)
}

// DeleteUser godoc
// @Summary 删除用户
// @Description 按 ID 删除后台用户。
// @Tags Admin-Users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "用户 ID"
// @Success 200 {object} dto.DeleteResponseBody
// @Failure 400 {object} response.ErrorBody
// @Failure 401 {object} response.ErrorBody
// @Failure 403 {object} response.ErrorBody
// @Failure 404 {object} response.ErrorBody
// @Failure 500 {object} response.ErrorBody
// @Router /admin/users/{id} [delete]
func (h *Handler) DeleteUser(c *gin.Context) {
	id, ok := parseUintParam(c, "id")
	if !ok {
		return
	}
	if err := h.userService.DeleteUser(id); err != nil {
		h.failServiceError(c, err, "delete user failed")
		return
	}
	response.Success(c, gin.H{"deleted": true})
}

// BatchDeleteUsers godoc
// @Summary 批量删除用户
// @Description 按 ID 集合批量删除后台用户。
// @Tags Admin-Users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body dto.BatchDeleteRequest true "批量删除用户请求"
// @Success 200 {object} dto.BatchDeleteResponseBody
// @Failure 400 {object} response.ErrorBody
// @Failure 401 {object} response.ErrorBody
// @Failure 403 {object} response.ErrorBody
// @Failure 404 {object} response.ErrorBody
// @Failure 500 {object} response.ErrorBody
// @Router /admin/users [delete]
func (h *Handler) BatchDeleteUsers(c *gin.Context) {
	var req dto.BatchDeleteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, errs.CodeInvalidParams, err.Error())
		return
	}
	deletedCount, err := h.userService.DeleteUsers(req.IDs)
	if err != nil {
		h.failServiceError(c, err, "batch delete users failed")
		return
	}
	response.Success(c, dto.BatchDeleteResult{DeletedCount: deletedCount})
}

// BatchUpdateUsersStatus godoc
// @Summary 批量启停用户
// @Description 按 ID 集合批量更新用户状态。
// @Tags Admin-Users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body dto.BatchStatusRequest true "批量更新用户状态请求"
// @Success 200 {object} dto.BatchStatusResponseBody
// @Failure 400 {object} response.ErrorBody
// @Failure 401 {object} response.ErrorBody
// @Failure 403 {object} response.ErrorBody
// @Failure 404 {object} response.ErrorBody
// @Failure 500 {object} response.ErrorBody
// @Router /admin/users/status [patch]
func (h *Handler) BatchUpdateUsersStatus(c *gin.Context) {
	var req dto.BatchStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, errs.CodeInvalidParams, err.Error())
		return
	}
	updatedCount, err := h.userService.UpdateUsersStatus(req.IDs, req.Status)
	if err != nil {
		h.failServiceError(c, err, "batch update users status failed")
		return
	}
	response.Success(c, dto.BatchStatusResult{UpdatedCount: updatedCount})
}

