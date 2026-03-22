package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"backend/internal/errs"
	"backend/internal/domains/iam/dto"
	"backend/internal/response"
)

// ListMenus GoDoc
// @Summary 获取菜单列表
// @Description 返回后台菜单列表。
// @Tags Admin-Menus
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param page query int false "页码" default(1)
// @Param page_size query int false "每页数量" default(20)
// @Param status query int false "状态"
// @Param type query int false "菜单类型"
// @Param parent_id query int false "父级 ID"
// @Param category query string false "分类"
// @Param keyword query string false "名称/路由名/权限搜索"
// @Success 200 {object} dto.MenuListResponseBody
// @Failure 401 {object} response.ErrorBody
// @Failure 403 {object} response.ErrorBody
// @Failure 500 {object} response.ErrorBody
// @Router /admin/menus [get]
func (h *Handler) ListMenus(c *gin.Context) {
	var query dto.MenuListQuery
	if !bindListQuery(c, &query) {
		return
	}
	menus, err := h.menuService.ListMenus(query)
	if err != nil {
		h.failServiceError(c, err, "list menus failed")
		return
	}
	response.Success(c, menus)
}

// GetMenu GoDoc
// @Summary 获取菜单详情
// @Description 按 ID 返回后台菜单详情。
// @Tags Admin-Menus
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "菜单 ID"
// @Success 200 {object} dto.MenuResponseBody
// @Failure 400 {object} response.ErrorBody
// @Failure 401 {object} response.ErrorBody
// @Failure 403 {object} response.ErrorBody
// @Failure 404 {object} response.ErrorBody
// @Failure 500 {object} response.ErrorBody
// @Router /admin/menus/{id} [get]
func (h *Handler) GetMenu(c *gin.Context) {
	id, ok := parseUintParam(c, "id")
	if !ok {
		return
	}
	menu, err := h.menuService.GetMenu(id)
	if err != nil {
		h.failServiceError(c, err, "get menu failed")
		return
	}
	response.Success(c, menu)
}

// CreateMenu GoDoc
// @Summary 创建菜单
// @Description 创建后台菜单或权限节点。
// @Tags Admin-Menus
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body dto.CreateMenuRequest true "创建菜单请求"
// @Success 200 {object} dto.MenuResponseBody
// @Failure 400 {object} response.ErrorBody
// @Failure 401 {object} response.ErrorBody
// @Failure 403 {object} response.ErrorBody
// @Failure 500 {object} response.ErrorBody
// @Router /admin/menus [post]
func (h *Handler) CreateMenu(c *gin.Context) {
	var req dto.CreateMenuRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, errs.CodeInvalidParams, err.Error())
		return
	}
	menu, err := h.menuService.CreateMenu(req)
	if err != nil {
		h.failServiceError(c, err, "create menu failed")
		return
	}
	response.Success(c, menu)
}

// UpdateMenu GoDoc
// @Summary 更新菜单
// @Description 按 ID 更新后台菜单或权限节点。
// @Tags Admin-Menus
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "菜单 ID"
// @Param request body dto.UpdateMenuRequest true "更新菜单请求"
// @Success 200 {object} dto.MenuResponseBody
// @Failure 400 {object} response.ErrorBody
// @Failure 401 {object} response.ErrorBody
// @Failure 403 {object} response.ErrorBody
// @Failure 404 {object} response.ErrorBody
// @Failure 500 {object} response.ErrorBody
// @Router /admin/menus/{id} [put]
func (h *Handler) UpdateMenu(c *gin.Context) {
	id, ok := parseUintParam(c, "id")
	if !ok {
		return
	}
	var req dto.UpdateMenuRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, errs.CodeInvalidParams, err.Error())
		return
	}
	menu, err := h.menuService.UpdateMenu(id, req)
	if err != nil {
		h.failServiceError(c, err, "update menu failed")
		return
	}
	response.Success(c, menu)
}

// DeleteMenu GoDoc
// @Summary 删除菜单
// @Description 按 ID 删除后台菜单或权限节点。
// @Tags Admin-Menus
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "菜单 ID"
// @Success 200 {object} dto.DeleteResponseBody
// @Failure 400 {object} response.ErrorBody
// @Failure 401 {object} response.ErrorBody
// @Failure 403 {object} response.ErrorBody
// @Failure 404 {object} response.ErrorBody
// @Failure 500 {object} response.ErrorBody
// @Router /admin/menus/{id} [delete]
func (h *Handler) DeleteMenu(c *gin.Context) {
	id, ok := parseUintParam(c, "id")
	if !ok {
		return
	}
	if err := h.menuService.DeleteMenu(id); err != nil {
		h.failServiceError(c, err, "delete menu failed")
		return
	}
	response.Success(c, gin.H{"deleted": true})
}

// BatchDeleteMenus GoDoc
// @Summary 批量删除菜单
// @Description 按 ID 集合批量删除后台菜单或权限节点。
// @Tags Admin-Menus
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body dto.BatchDeleteRequest true "批量删除菜单请求"
// @Success 200 {object} dto.BatchDeleteResponseBody
// @Failure 400 {object} response.ErrorBody
// @Failure 401 {object} response.ErrorBody
// @Failure 403 {object} response.ErrorBody
// @Failure 404 {object} response.ErrorBody
// @Failure 500 {object} response.ErrorBody
// @Router /admin/menus [delete]
func (h *Handler) BatchDeleteMenus(c *gin.Context) {
	var req dto.BatchDeleteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, errs.CodeInvalidParams, err.Error())
		return
	}
	deletedCount, err := h.menuService.DeleteMenus(req.IDs)
	if err != nil {
		h.failServiceError(c, err, "batch delete menus failed")
		return
	}
	response.Success(c, dto.BatchDeleteResult{DeletedCount: deletedCount})
}

// BatchUpdateMenusStatus GoDoc
// @Summary 批量启停菜单
// @Description 按 ID 集合批量更新菜单状态。
// @Tags Admin-Menus
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body dto.BatchStatusRequest true "批量更新菜单状态请求"
// @Success 200 {object} dto.BatchStatusResponseBody
// @Failure 400 {object} response.ErrorBody
// @Failure 401 {object} response.ErrorBody
// @Failure 403 {object} response.ErrorBody
// @Failure 404 {object} response.ErrorBody
// @Failure 500 {object} response.ErrorBody
// @Router /admin/menus/status [patch]
func (h *Handler) BatchUpdateMenusStatus(c *gin.Context) {
	var req dto.BatchStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, errs.CodeInvalidParams, err.Error())
		return
	}
	updatedCount, err := h.menuService.UpdateMenusStatus(req.IDs, req.Status)
	if err != nil {
		h.failServiceError(c, err, "batch update menus status failed")
		return
	}
	response.Success(c, dto.BatchStatusResult{UpdatedCount: updatedCount})
}

