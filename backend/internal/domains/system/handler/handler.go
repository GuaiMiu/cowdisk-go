package handler

import "backend/internal/domains/system/service"

// Handler 负责承接 system 模块 HTTP 请求。
type Handler struct {
	infoService   service.InfoService
	configService service.ConfigService
}

func NewHandler(infoService service.InfoService, configService service.ConfigService) *Handler {
	return &Handler{
		infoService:   infoService,
		configService: configService,
	}
}
