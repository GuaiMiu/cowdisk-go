package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"backend/internal/errs"
	"backend/internal/response"
)

// Info godoc
// @Summary 获取系统信息
// @Description 返回应用、运行时、数据库和 Redis 的当前状态信息。
// @Tags System
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} dto.SystemInfoResponse
// @Failure 401 {object} response.ErrorBody
// @Failure 403 {object} response.ErrorBody
// @Failure 500 {object} response.ErrorBody
// @Router /system/info [get]
func (h *Handler) Info(c *gin.Context) {
	info, err := h.infoService.GetInfo()
	if err != nil {
		response.Fail(c, http.StatusInternalServerError, errs.CodeInternal, "get system info failed")
		return
	}

	response.Success(c, info)
}

