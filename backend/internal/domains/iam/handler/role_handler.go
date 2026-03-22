package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"backend/internal/errs"
	"backend/internal/domains/iam/dto"
	"backend/internal/response"
)

// ListRoles godoc
// @Summary 获取角色列表
// @Description 返回后台角色列表。
// @Tags Admin-Roles
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param page query int false "页码" default(1)
// @Param page_size query int false "每页数量" default(20)
// @Param status query int false "状态"
// @Param keyword query string false "角色名/描述搜索"
// @Success 200 {object} dto.RoleListResponseBody
// @Failure 401 {object} response.ErrorBody
// @Failure 403 {object} response.ErrorBody
// @Failure 500 {object} response.ErrorBody
// @Router /admin/roles [get]
func (h *Handler) ListRoles(c *gin.Context) {
	var query dto.RoleListQuery
	if !bindListQuery(c, &query) {
		return
	}
	roles, err := h.roleService.ListRoles(query)
	if err != nil {
		h.failServiceError(c, err, "list roles failed")
		return
	}
	response.Success(c, roles)
}

// GetRole godoc
// @Summary 获取角色详情
// @Description 按 ID 返回后台角色详情。
// @Tags Admin-Roles
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "角色 ID"
// @Success 200 {object} dto.RoleResponseBody
// @Failure 400 {object} response.ErrorBody
// @Failure 401 {object} response.ErrorBody
// @Failure 403 {object} response.ErrorBody
// @Failure 404 {object} response.ErrorBody
// @Failure 500 {object} response.ErrorBody
// @Router /admin/roles/{id} [get]
func (h *Handler) GetRole(c *gin.Context) {
	id, ok := parseUintParam(c, "id")
	if !ok {
		return
	}
	role, err := h.roleService.GetRole(id)
	if err != nil {
		h.failServiceError(c, err, "get role failed")
		return
	}
	response.Success(c, role)
}

// CreateRole godoc
// @Summary 创建角色
// @Description 创建后台角色并绑定菜单权限。
// @Tags Admin-Roles
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body dto.CreateRoleRequest true "创建角色请求"
// @Success 200 {object} dto.RoleResponseBody
// @Failure 400 {object} response.ErrorBody
// @Failure 401 {object} response.ErrorBody
// @Failure 403 {object} response.ErrorBody
// @Failure 500 {object} response.ErrorBody
// @Router /admin/roles [post]
func (h *Handler) CreateRole(c *gin.Context) {
	var req dto.CreateRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, errs.CodeInvalidParams, err.Error())
		return
	}
	role, err := h.roleService.CreateRole(req)
	if err != nil {
		h.failServiceError(c, err, "create role failed")
		return
	}
	response.Success(c, role)
}

// UpdateRole godoc
// @Summary 更新角色
// @Description 按 ID 更新后台角色信息。
// @Tags Admin-Roles
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "角色 ID"
// @Param request body dto.UpdateRoleRequest true "更新角色请求"
// @Success 200 {object} dto.RoleResponseBody
// @Failure 400 {object} response.ErrorBody
// @Failure 401 {object} response.ErrorBody
// @Failure 403 {object} response.ErrorBody
// @Failure 404 {object} response.ErrorBody
// @Failure 500 {object} response.ErrorBody
// @Router /admin/roles/{id} [put]
func (h *Handler) UpdateRole(c *gin.Context) {
	id, ok := parseUintParam(c, "id")
	if !ok {
		return
	}
	var req dto.UpdateRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, errs.CodeInvalidParams, err.Error())
		return
	}
	role, err := h.roleService.UpdateRole(id, req)
	if err != nil {
		h.failServiceError(c, err, "update role failed")
		return
	}
	response.Success(c, role)
}

// DeleteRole godoc
// @Summary 删除角色
// @Description 按 ID 删除后台角色。
// @Tags Admin-Roles
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "角色 ID"
// @Success 200 {object} dto.DeleteResponseBody
// @Failure 400 {object} response.ErrorBody
// @Failure 401 {object} response.ErrorBody
// @Failure 403 {object} response.ErrorBody
// @Failure 404 {object} response.ErrorBody
// @Failure 500 {object} response.ErrorBody
// @Router /admin/roles/{id} [delete]
func (h *Handler) DeleteRole(c *gin.Context) {
	id, ok := parseUintParam(c, "id")
	if !ok {
		return
	}
	if err := h.roleService.DeleteRole(id); err != nil {
		h.failServiceError(c, err, "delete role failed")
		return
	}
	response.Success(c, gin.H{"deleted": true})
}

// BatchDeleteRoles godoc
// @Summary 批量删除角色
// @Description 按 ID 集合批量删除后台角色。
// @Tags Admin-Roles
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body dto.BatchDeleteRequest true "批量删除角色请求"
// @Success 200 {object} dto.BatchDeleteResponseBody
// @Failure 400 {object} response.ErrorBody
// @Failure 401 {object} response.ErrorBody
// @Failure 403 {object} response.ErrorBody
// @Failure 404 {object} response.ErrorBody
// @Failure 500 {object} response.ErrorBody
// @Router /admin/roles [delete]
func (h *Handler) BatchDeleteRoles(c *gin.Context) {
	var req dto.BatchDeleteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, errs.CodeInvalidParams, err.Error())
		return
	}
	deletedCount, err := h.roleService.DeleteRoles(req.IDs)
	if err != nil {
		h.failServiceError(c, err, "batch delete roles failed")
		return
	}
	response.Success(c, dto.BatchDeleteResult{DeletedCount: deletedCount})
}

// BatchUpdateRolesStatus godoc
// @Summary 批量启停角色
// @Description 按 ID 集合批量更新角色状态。
// @Tags Admin-Roles
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body dto.BatchStatusRequest true "批量更新角色状态请求"
// @Success 200 {object} dto.BatchStatusResponseBody
// @Failure 400 {object} response.ErrorBody
// @Failure 401 {object} response.ErrorBody
// @Failure 403 {object} response.ErrorBody
// @Failure 404 {object} response.ErrorBody
// @Failure 500 {object} response.ErrorBody
// @Router /admin/roles/status [patch]
func (h *Handler) BatchUpdateRolesStatus(c *gin.Context) {
	var req dto.BatchStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, errs.CodeInvalidParams, err.Error())
		return
	}
	updatedCount, err := h.roleService.UpdateRolesStatus(req.IDs, req.Status)
	if err != nil {
		h.failServiceError(c, err, "batch update roles status failed")
		return
	}
	response.Success(c, dto.BatchStatusResult{UpdatedCount: updatedCount})
}

