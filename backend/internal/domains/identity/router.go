package identity

import (
	"github.com/gin-gonic/gin"

	"backend/internal/domains/identity/handler"
)

func RegisterRoutes(v1 *gin.RouterGroup, h *handler.Handler, authn gin.HandlerFunc) {
	auth := v1.Group("/auth")
	registerPublicRoutes(auth, h)

	authProtected := auth.Group("")
	authProtected.Use(authn)
	registerProfileRoutes(authProtected, h)
	registerSecurityRoutes(authProtected, h)
	registerSessionRoutes(authProtected, h)
}

func registerPublicRoutes(group *gin.RouterGroup, h *handler.Handler) {
	group.POST("/email-codes", h.SendEmailCode)
	group.POST("/register", h.Register)
	group.POST("/login", h.Login)
	group.POST("/login/verification/email", h.VerifyLoginEmail)
	group.POST("/login/verification/totp", h.VerifyLoginTotp)
	group.POST("/login/verification/recovery-code", h.VerifyLoginRecoveryCode)
	group.POST("/password-reset/email-codes", h.ForgotPassword)
	group.POST("/password-reset/confirm", h.ResetPassword)
}

func registerProfileRoutes(group *gin.RouterGroup, h *handler.Handler) {
	group.POST("/logout", h.Logout)
	group.GET("/me", h.Me)
	group.PATCH("/profile", h.UpdateProfile)
	group.GET("/bootstrap", h.Bootstrap)
	group.GET("/permissions", h.Permissions)
	group.GET("/menus", h.Menus)
	group.GET("/preferences", h.Preferences)
	group.PATCH("/preferences", h.UpdatePreferences)
	group.POST("/password/change", h.ChangePassword)
}

func registerSecurityRoutes(group *gin.RouterGroup, h *handler.Handler) {
	group.POST("/security/email/verification-code", h.SendCurrentUserEmailVerifyCode)
	group.POST("/security/email/verification", h.VerifyCurrentUserEmail)
	group.GET("/security/email-second-verification", h.EmailSecurity)
	group.PATCH("/security/email-second-verification", h.UpdateEmailSecurity)
	group.GET("/security/totp", h.TotpSecurity)
	group.POST("/security/totp/setup", h.SetupTotp)
	group.POST("/security/totp/activation", h.ConfirmTotp)
	group.POST("/security/totp/deactivation", h.DisableTotp)
	group.POST("/security/totp/recovery-codes", h.RegenerateRecoveryCodes)
}

func registerSessionRoutes(group *gin.RouterGroup, h *handler.Handler) {
	group.GET("/sessions", h.Sessions)
	group.DELETE("/sessions/:sessionID", h.KickSession)
}
