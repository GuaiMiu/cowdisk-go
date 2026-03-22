package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"backend/internal/errs"
	"backend/internal/domains/identity/dto"
	"backend/internal/response"
)

// SendEmailCode godoc
// @Summary 发送邮箱验证码
// @Description 按场景发送注册、重置密码或登录二次验证验证码。
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body dto.SendEmailCodeRequest true "发送验证码请求"
// @Success 200 {object} dto.SendEmailCodeResponseBody
// @Failure 400 {object} response.ErrorBody
// @Failure 500 {object} response.ErrorBody
// @Router /auth/email-codes [post]
func (h *Handler) SendEmailCode(c *gin.Context) {
	var req dto.SendEmailCodeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, errs.CodeInvalidParams, resolveAuthBindError(err))
		return
	}
	data, err := h.codeService.SendEmailCode(req)
	if err != nil {
		h.failServiceError(c, err, "send email code failed")
		return
	}
	response.Success(c, data)
}

// Register godoc
// @Summary 用户注册
// @Description 注册新用户并默认绑定普通用户角色。
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body dto.RegisterRequest true "注册请求"
// @Success 200 {object} dto.UserResponse
// @Failure 400 {object} response.ErrorBody
// @Failure 500 {object} response.ErrorBody
// @Router /auth/register [post]
func (h *Handler) Register(c *gin.Context) {
	var req dto.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, errs.CodeInvalidParams, resolveAuthBindError(err))
		return
	}

	user, err := h.codeService.Register(req)
	if err != nil {
		h.failServiceError(c, err, "register failed")
		return
	}

	response.Success(c, user)
}

// ForgotPassword godoc
// @Summary 发送找回密码验证码
// @Description 通过邮箱发送重置密码验证码，不暴露邮箱是否存在。
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body dto.ForgotPasswordRequest true "找回密码请求"
// @Success 200 {object} dto.SendEmailCodeResponseBody
// @Failure 400 {object} response.ErrorBody
// @Failure 500 {object} response.ErrorBody
// @Router /auth/password-reset/email-codes [post]
func (h *Handler) ForgotPassword(c *gin.Context) {
	var req dto.ForgotPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, errs.CodeInvalidParams, resolveAuthBindError(err))
		return
	}
	data, err := h.codeService.ForgotPassword(req)
	if err != nil {
		h.failServiceError(c, err, "forgot password failed")
		return
	}
	response.Success(c, data)
}

// ResetPassword godoc
// @Summary 重置密码
// @Description 使用邮箱验证码重置密码。
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body dto.ResetPasswordRequest true "重置密码请求"
// @Success 200 {object} dto.SendEmailCodeResponseBody
// @Failure 400 {object} response.ErrorBody
// @Failure 401 {object} response.ErrorBody
// @Failure 500 {object} response.ErrorBody
// @Router /auth/password-reset/confirm [post]
func (h *Handler) ResetPassword(c *gin.Context) {
	var req dto.ResetPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, errs.CodeInvalidParams, resolveAuthBindError(err))
		return
	}
	if err := h.codeService.ResetPassword(req); err != nil {
		h.failServiceError(c, err, "reset password failed")
		return
	}
	response.Success(c, gin.H{"changed": true})
}

// SendCurrentUserEmailVerifyCode godoc
// @Summary 发送当前用户邮箱验证验证码
// @Description 为当前登录用户的绑定邮箱发送验证验证码。
// @Tags Auth
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} dto.SendEmailCodeResponseBody
// @Failure 401 {object} response.ErrorBody
// @Failure 500 {object} response.ErrorBody
// @Router /auth/security/email/verification-code [post]
func (h *Handler) SendCurrentUserEmailVerifyCode(c *gin.Context) {
	userID, _, ok := mustAuthContext(c)
	if !ok {
		return
	}
	data, err := h.codeService.SendCurrentUserEmailVerifyCode(userID)
	if err != nil {
		h.failServiceError(c, err, "send current user email verify code failed")
		return
	}
	response.Success(c, data)
}

