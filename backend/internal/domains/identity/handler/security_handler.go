package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"backend/internal/errs"
	"backend/internal/domains/identity/dto"
	"backend/internal/response"
)

// VerifyCurrentUserEmail godoc
// @Summary 验证当前用户邮箱
// @Description 提交邮箱验证码后，将当前登录用户邮箱标记为已验证。
// @Tags Auth
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body dto.VerifyCurrentUserEmailRequest true "邮箱验证请求"
// @Success 200 {object} dto.UserResponse
// @Failure 400 {object} response.ErrorBody
// @Failure 401 {object} response.ErrorBody
// @Failure 500 {object} response.ErrorBody
// @Router /auth/security/email/verification [post]
func (h *Handler) VerifyCurrentUserEmail(c *gin.Context) {
	userID, _, ok := mustAuthContext(c)
	if !ok {
		return
	}
	var req dto.VerifyCurrentUserEmailRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, errs.CodeInvalidParams, resolveAuthBindError(err))
		return
	}
	data, err := h.securityService.VerifyCurrentUserEmail(userID, req)
	if err != nil {
		h.failServiceError(c, err, "verify current user email failed")
		return
	}
	response.Success(c, data)
}

// EmailSecurity godoc
// @Summary 获取邮箱安全设置
// @Description 返回当前用户邮箱验证与登录后二次邮箱验证状态。
// @Tags Auth
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} dto.EmailSecurityResponseBody
// @Failure 401 {object} response.ErrorBody
// @Failure 500 {object} response.ErrorBody
// @Router /auth/security/email-second-verification [get]
func (h *Handler) EmailSecurity(c *gin.Context) {
	userID, _, ok := mustAuthContext(c)
	if !ok {
		return
	}
	data, err := h.securityService.GetEmailSecurity(userID)
	if err != nil {
		h.failServiceError(c, err, "get email security failed")
		return
	}
	response.Success(c, data)
}

// UpdateEmailSecurity godoc
// @Summary 更新邮箱二次验证开关
// @Description 开启或关闭密码登录后的邮箱二次验证。
// @Tags Auth
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body dto.UpdateEmailSecondVerifyRequest true "邮箱二次验证开关请求"
// @Success 200 {object} dto.EmailSecurityResponseBody
// @Failure 400 {object} response.ErrorBody
// @Failure 401 {object} response.ErrorBody
// @Failure 500 {object} response.ErrorBody
// @Router /auth/security/email-second-verification [patch]
func (h *Handler) UpdateEmailSecurity(c *gin.Context) {
	userID, _, ok := mustAuthContext(c)
	if !ok {
		return
	}
	var req dto.UpdateEmailSecondVerifyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, errs.CodeInvalidParams, resolveAuthBindError(err))
		return
	}
	data, err := h.securityService.UpdateEmailSecondVerify(userID, req)
	if err != nil {
		h.failServiceError(c, err, "update email security failed")
		return
	}
	response.Success(c, data)
}

// TotpSecurity godoc
// @Summary 获取 TOTP 安全状态
// @Description 返回当前用户的 TOTP 是否已启用或处于待确认状态。
// @Tags Auth
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} dto.TotpSecurityResponseBody
// @Failure 401 {object} response.ErrorBody
// @Failure 500 {object} response.ErrorBody
// @Router /auth/security/totp [get]
func (h *Handler) TotpSecurity(c *gin.Context) {
	userID, _, ok := mustAuthContext(c)
	if !ok {
		return
	}
	data, err := h.securityService.GetTotpSecurity(userID)
	if err != nil {
		h.failServiceError(c, err, "get totp security failed")
		return
	}
	response.Success(c, data)
}

// SetupTotp godoc
// @Summary 生成 TOTP 密钥
// @Description 校验当前密码后，为当前用户生成新的待确认 TOTP 密钥。
// @Tags Auth
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body dto.SetupTotpRequest true "生成 TOTP 密钥请求"
// @Success 200 {object} dto.TotpSetupResponseBody
// @Failure 400 {object} response.ErrorBody
// @Failure 401 {object} response.ErrorBody
// @Failure 500 {object} response.ErrorBody
// @Router /auth/security/totp/setup [post]
func (h *Handler) SetupTotp(c *gin.Context) {
	userID, _, ok := mustAuthContext(c)
	if !ok {
		return
	}
	var req dto.SetupTotpRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, errs.CodeInvalidParams, resolveAuthBindError(err))
		return
	}
	data, err := h.securityService.SetupTotp(userID, req)
	if err != nil {
		h.failServiceError(c, err, "setup totp failed")
		return
	}
	response.Success(c, data)
}

// ConfirmTotp godoc
// @Summary 确认启用 TOTP
// @Description 使用认证器中的 6 位验证码确认启用当前待确认的 TOTP 密钥。
// @Tags Auth
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body dto.ConfirmTotpRequest true "确认启用 TOTP 请求"
// @Success 200 {object} dto.ConfirmTotpResponseBody
// @Failure 400 {object} response.ErrorBody
// @Failure 401 {object} response.ErrorBody
// @Failure 500 {object} response.ErrorBody
// @Router /auth/security/totp/activation [post]
func (h *Handler) ConfirmTotp(c *gin.Context) {
	userID, _, ok := mustAuthContext(c)
	if !ok {
		return
	}
	var req dto.ConfirmTotpRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, errs.CodeInvalidParams, resolveAuthBindError(err))
		return
	}
	data, err := h.securityService.ConfirmTotp(userID, req)
	if err != nil {
		h.failServiceError(c, err, "confirm totp failed")
		return
	}
	response.Success(c, data)
}

// RegenerateRecoveryCodes godoc
// @Summary 重新生成恢复码
// @Description 校验当前密码和 TOTP 验证码后，为当前用户轮换一组新的恢复码。
// @Tags Auth
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body dto.RegenerateRecoveryCodesRequest true "重新生成恢复码请求"
// @Success 200 {object} dto.RecoveryCodesResponseBody
// @Failure 400 {object} response.ErrorBody
// @Failure 401 {object} response.ErrorBody
// @Failure 500 {object} response.ErrorBody
// @Router /auth/security/totp/recovery-codes [post]
func (h *Handler) RegenerateRecoveryCodes(c *gin.Context) {
	userID, _, ok := mustAuthContext(c)
	if !ok {
		return
	}
	var req dto.RegenerateRecoveryCodesRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, errs.CodeInvalidParams, resolveAuthBindError(err))
		return
	}
	data, err := h.securityService.RegenerateRecoveryCodes(userID, req)
	if err != nil {
		h.failServiceError(c, err, "regenerate recovery codes failed")
		return
	}
	response.Success(c, data)
}

// DisableTotp godoc
// @Summary 关闭 TOTP
// @Description 校验当前密码和当前 TOTP 验证码后，关闭当前用户的 TOTP 登录保护。
// @Tags Auth
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body dto.DisableTotpRequest true "关闭 TOTP 请求"
// @Success 200 {object} dto.TotpSecurityResponseBody
// @Failure 400 {object} response.ErrorBody
// @Failure 401 {object} response.ErrorBody
// @Failure 500 {object} response.ErrorBody
// @Router /auth/security/totp/deactivation [post]
func (h *Handler) DisableTotp(c *gin.Context) {
	userID, _, ok := mustAuthContext(c)
	if !ok {
		return
	}
	var req dto.DisableTotpRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, errs.CodeInvalidParams, resolveAuthBindError(err))
		return
	}
	data, err := h.securityService.DisableTotp(userID, req)
	if err != nil {
		h.failServiceError(c, err, "disable totp failed")
		return
	}
	response.Success(c, data)
}

