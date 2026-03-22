package handler

import "backend/internal/domains/identity/service"

// Handler handles auth HTTP endpoints.
type Handler struct {
	codeService     service.CodeService
	loginService    service.LoginService
	securityService service.SecurityService
	profileService  service.ProfileService
}

func NewHandler(codeService service.CodeService, loginService service.LoginService, securityService service.SecurityService, profileService service.ProfileService) *Handler {
	return &Handler{
		codeService:     codeService,
		loginService:    loginService,
		securityService: securityService,
		profileService:  profileService,
	}
}

