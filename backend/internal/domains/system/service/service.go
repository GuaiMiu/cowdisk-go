package service

import "backend/internal/domains/system/dto"

type ConfigService interface {
	GetConfig() (dto.SystemConfigResponse, error)
	UpdateStorage(operatorID uint64, req dto.UpdateStorageConfigRequest) (dto.StorageConfigVO, error)
	UpdateSecurity(operatorID uint64, req dto.UpdateSecurityConfigRequest) (dto.SecurityConfigVO, error)
	UpdateUpload(operatorID uint64, req dto.UpdateUploadConfigRequest) (dto.UploadConfigVO, error)
	UpdateSiteDisplay(operatorID uint64, req dto.UpdateSiteDisplayConfigRequest) (dto.SiteDisplayConfigVO, error)
}
