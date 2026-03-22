package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"backend/internal/errs"
	"backend/internal/domains/identity/dto"
	"backend/internal/domains/identity/service"
	"backend/internal/response"
)

// Login godoc
// @Summary 用户登录
// @Description 使用用户名和密码登录并创建会话。
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body dto.LoginRequest true "登录请求"
// @Success 200 {object} dto.LoginResponseBody
// @Failure 400 {object} response.ErrorBody
// @Failure 401 {object} response.ErrorBody
// @Failure 500 {object} response.ErrorBody
// @Router /auth/login [post]
func (h *Handler) Login(c *gin.Context) {
	var req dto.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, errs.CodeInvalidParams, resolveAuthBindError(err))
		return
	}

	data, err := h.loginService.Login(req, service.LoginMeta{
		DeviceID:  c.GetHeader("X-Device-ID"),
		UserAgent: c.Request.UserAgent(),
		IP:        c.ClientIP(),
	})
	if err != nil {
		h.failServiceError(c, err, "login failed")
		return
	}

	response.Success(c, data)
}

// VerifyLoginEmail godoc
// @Summary 二次邮箱验证完成登录
// @Description 提交 challenge token 和邮箱验证码，完成密码登录后的二次验证。
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body dto.VerifyLoginEmailRequest true "二次验证请求"
// @Success 200 {object} dto.LoginResponseBody
// @Failure 400 {object} response.ErrorBody
// @Failure 401 {object} response.ErrorBody
// @Failure 500 {object} response.ErrorBody
// @Router /auth/login/verification/email [post]
func (h *Handler) VerifyLoginEmail(c *gin.Context) {
	var req dto.VerifyLoginEmailRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, errs.CodeInvalidParams, resolveAuthBindError(err))
		return
	}
	data, err := h.loginService.VerifyLoginEmail(req, service.LoginMeta{
		DeviceID:  c.GetHeader("X-Device-ID"),
		UserAgent: c.Request.UserAgent(),
		IP:        c.ClientIP(),
	})
	if err != nil {
		h.failServiceError(c, err, "verify login email failed")
		return
	}
	response.Success(c, data)
}

// VerifyLoginTotp godoc
// @Summary TOTP 二次验证完成登录
// @Description 提交 challenge token 和 TOTP 验证码，完成密码登录后的二次验证。
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body dto.VerifyLoginTotpRequest true "TOTP 二次验证请求"
// @Success 200 {object} dto.LoginResponseBody
// @Failure 400 {object} response.ErrorBody
// @Failure 401 {object} response.ErrorBody
// @Failure 500 {object} response.ErrorBody
// @Router /auth/login/verification/totp [post]
func (h *Handler) VerifyLoginTotp(c *gin.Context) {
	var req dto.VerifyLoginTotpRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, errs.CodeInvalidParams, resolveAuthBindError(err))
		return
	}
	data, err := h.loginService.VerifyLoginTotp(req, service.LoginMeta{
		DeviceID:  c.GetHeader("X-Device-ID"),
		UserAgent: c.Request.UserAgent(),
		IP:        c.ClientIP(),
	})
	if err != nil {
		h.failServiceError(c, err, "verify login totp failed")
		return
	}
	response.Success(c, data)
}

// VerifyLoginRecoveryCode godoc
// @Summary 恢复码完成登录
// @Description 提交 challenge token 和恢复码，作为 TOTP 不可用时的备用登录方式。
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body dto.VerifyLoginRecoveryCodeRequest true "恢复码登录请求"
// @Success 200 {object} dto.LoginResponseBody
// @Failure 400 {object} response.ErrorBody
// @Failure 401 {object} response.ErrorBody
// @Failure 500 {object} response.ErrorBody
// @Router /auth/login/verification/recovery-code [post]
func (h *Handler) VerifyLoginRecoveryCode(c *gin.Context) {
	var req dto.VerifyLoginRecoveryCodeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, errs.CodeInvalidParams, resolveAuthBindError(err))
		return
	}
	data, err := h.loginService.VerifyLoginRecoveryCode(req, service.LoginMeta{
		DeviceID:  c.GetHeader("X-Device-ID"),
		UserAgent: c.Request.UserAgent(),
		IP:        c.ClientIP(),
	})
	if err != nil {
		h.failServiceError(c, err, "verify login recovery code failed")
		return
	}
	response.Success(c, data)
}

