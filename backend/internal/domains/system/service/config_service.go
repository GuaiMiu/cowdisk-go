package service

import (
	"encoding/json"
	"strings"

	"backend/internal/domains/system/dto"
	systemmodel "backend/internal/domains/system/model"
	"backend/internal/domains/system/repository"
	"backend/internal/errs"
)

type configService struct {
	configRepo repository.ConfigRepository
}

func NewConfigService(configRepo repository.ConfigRepository) ConfigService {
	return &configService{configRepo: configRepo}
}

func (s *configService) GetConfig() (dto.SystemConfigResponse, error) {
	return s.configRepo.GetConfig()
}

func (s *configService) UpdateStorage(operatorID uint64, req dto.UpdateStorageConfigRequest) (dto.StorageConfigVO, error) {
	configs, err := s.configRepo.GetConfig()
	if err != nil {
		return dto.StorageConfigVO{}, err
	}
	storage := systemmodel.StorageConfig{
		ID:                   systemmodel.DefaultStorageConfigID,
		DefaultDriver:        strings.TrimSpace(req.DefaultDriver),
		DefaultQuotaGB:       req.DefaultQuotaGB,
		RecycleRetentionDays: req.RecycleRetentionDays,
		EnableAutoCleanup:    req.EnableAutoCleanup,
		UpdatedBy:            operatorID,
	}
	if err := validateStorage(storage); err != nil {
		return dto.StorageConfigVO{}, err
	}
	afterVO := dto.StorageConfigVO{
		DefaultDriver:        storage.DefaultDriver,
		DefaultQuotaGB:       storage.DefaultQuotaGB,
		RecycleRetentionDays: storage.RecycleRetentionDays,
		EnableAutoCleanup:    storage.EnableAutoCleanup,
	}
	if err := s.configRepo.UpdateStorage(&storage, operatorID, mustJSONString(configs.Storage), mustJSONString(afterVO)); err != nil {
		return dto.StorageConfigVO{}, err
	}
	return afterVO, nil
}

func (s *configService) UpdateSecurity(operatorID uint64, req dto.UpdateSecurityConfigRequest) (dto.SecurityConfigVO, error) {
	configs, err := s.configRepo.GetConfig()
	if err != nil {
		return dto.SecurityConfigVO{}, err
	}
	security := systemmodel.SecurityConfig{
		ID:                           systemmodel.DefaultSecurityConfigID,
		AllowRegister:                req.AllowRegister,
		AllowPasswordReset:           req.AllowPasswordReset,
		PasswordMinLength:            req.PasswordMinLength,
		RequireUppercase:             req.RequireUppercase,
		RequireLowercase:             req.RequireLowercase,
		RequireDigit:                 req.RequireDigit,
		SessionMaxDevices:            req.SessionMaxDevices,
		SessionIdleTimeoutMinutes:    req.SessionIdleTimeoutMinutes,
		NotifyOnNewDeviceLogin:       req.NotifyOnNewDeviceLogin,
		VerificationCodeTTLMinutes:   req.VerificationCodeTTLMinutes,
		EmailCodeRateLimitSeconds:    req.EmailCodeRateLimitSeconds,
		Force2FAForAdmins:            req.Force2FAForAdmins,
		RequireVerifiedEmailForLogin: req.RequireVerifiedEmailForLogin,
		InactiveFreezeDays:           req.InactiveFreezeDays,
		EnableIPWhitelist:            req.EnableIPWhitelist,
		IPWhitelist:                  strings.Join(normalizePolicyItems(req.IPWhitelist), ","),
		IPBlacklist:                  strings.Join(normalizePolicyItems(req.IPBlacklist), ","),
		LoginMaxFailures:             req.LoginMaxFailures,
		LoginLockMinutes:             req.LoginLockMinutes,
		UpdatedBy:                    operatorID,
	}
	if err := validateSecurity(security); err != nil {
		return dto.SecurityConfigVO{}, err
	}
	ipWhitelist := splitCSVText(security.IPWhitelist)
	ipBlacklist := splitCSVText(security.IPBlacklist)
	afterVO := dto.SecurityConfigVO{
		AllowRegister:                security.AllowRegister,
		AllowPasswordReset:           security.AllowPasswordReset,
		PasswordMinLength:            security.PasswordMinLength,
		RequireUppercase:             security.RequireUppercase,
		RequireLowercase:             security.RequireLowercase,
		RequireDigit:                 security.RequireDigit,
		SessionMaxDevices:            security.SessionMaxDevices,
		SessionIdleTimeoutMinutes:    security.SessionIdleTimeoutMinutes,
		NotifyOnNewDeviceLogin:       security.NotifyOnNewDeviceLogin,
		VerificationCodeTTLMinutes:   security.VerificationCodeTTLMinutes,
		EmailCodeRateLimitSeconds:    security.EmailCodeRateLimitSeconds,
		Force2FAForAdmins:            security.Force2FAForAdmins,
		RequireVerifiedEmailForLogin: security.RequireVerifiedEmailForLogin,
		InactiveFreezeDays:           security.InactiveFreezeDays,
		EnableIPWhitelist:            security.EnableIPWhitelist,
		IPWhitelist:                  ipWhitelist,
		IPBlacklist:                  ipBlacklist,
		LoginMaxFailures:             security.LoginMaxFailures,
		LoginLockMinutes:             security.LoginLockMinutes,
	}
	if err := s.configRepo.UpdateSecurity(&security, operatorID, mustJSONString(configs.Security), mustJSONString(afterVO)); err != nil {
		return dto.SecurityConfigVO{}, err
	}
	return afterVO, nil
}

func (s *configService) UpdateUpload(operatorID uint64, req dto.UpdateUploadConfigRequest) (dto.UploadConfigVO, error) {
	configs, err := s.configRepo.GetConfig()
	if err != nil {
		return dto.UploadConfigVO{}, err
	}
	allowedTypes := normalizeFileTypes(req.AllowedFileTypes)
	blockedTypes := normalizeFileTypes(req.BlockedFileTypes)
	upload := systemmodel.UploadConfig{
		ID:                           systemmodel.DefaultUploadConfigID,
		MaxFileSizeMB:                req.MaxFileSizeMB,
		ChunkSizeMB:                  req.ChunkSizeMB,
		ChunkThresholdMB:             req.ChunkThresholdMB,
		EnableResumeUpload:           req.EnableResumeUpload,
		UserUploadConcurrency:        req.UserUploadConcurrency,
		AllowedFileTypes:             strings.Join(allowedTypes, ","),
		BlockedFileTypes:             strings.Join(blockedTypes, ","),
		NameConflictPolicy:           strings.TrimSpace(req.NameConflictPolicy),
		EnableInstantUpload:          req.EnableInstantUpload,
		UploadSessionTTLMinutes:      req.UploadSessionTTLMinutes,
		IncompleteUploadCleanupHours: req.IncompleteUploadCleanupHours,
		BatchUploadFileLimit:         req.BatchUploadFileLimit,
		UpdatedBy:                    operatorID,
	}
	if err := validateUpload(upload, allowedTypes, blockedTypes); err != nil {
		return dto.UploadConfigVO{}, err
	}
	afterVO := dto.UploadConfigVO{
		MaxFileSizeMB:                upload.MaxFileSizeMB,
		ChunkSizeMB:                  upload.ChunkSizeMB,
		ChunkThresholdMB:             upload.ChunkThresholdMB,
		EnableResumeUpload:           upload.EnableResumeUpload,
		UserUploadConcurrency:        upload.UserUploadConcurrency,
		AllowedFileTypes:             allowedTypes,
		BlockedFileTypes:             blockedTypes,
		NameConflictPolicy:           upload.NameConflictPolicy,
		EnableInstantUpload:          upload.EnableInstantUpload,
		UploadSessionTTLMinutes:      upload.UploadSessionTTLMinutes,
		IncompleteUploadCleanupHours: upload.IncompleteUploadCleanupHours,
		BatchUploadFileLimit:         upload.BatchUploadFileLimit,
	}
	if err := s.configRepo.UpdateUpload(&upload, operatorID, mustJSONString(configs.Upload), mustJSONString(afterVO)); err != nil {
		return dto.UploadConfigVO{}, err
	}
	return afterVO, nil
}

func (s *configService) UpdateSiteDisplay(operatorID uint64, req dto.UpdateSiteDisplayConfigRequest) (dto.SiteDisplayConfigVO, error) {
	configs, err := s.configRepo.GetConfig()
	if err != nil {
		return dto.SiteDisplayConfigVO{}, err
	}
	siteDisplay := systemmodel.SiteDisplayConfig{
		ID:                 systemmodel.DefaultSiteDisplayConfigID,
		SiteName:           strings.TrimSpace(req.SiteName),
		BrowserTitle:       strings.TrimSpace(req.BrowserTitle),
		LogoURL:            strings.TrimSpace(req.LogoURL),
		FaviconURL:         strings.TrimSpace(req.FaviconURL),
		CopyrightText:      strings.TrimSpace(req.CopyrightText),
		FooterExtraText:    strings.TrimSpace(req.FooterExtraText),
		LoginTitle:         strings.TrimSpace(req.LoginTitle),
		LoginSubtitle:      strings.TrimSpace(req.LoginSubtitle),
		LoginBackgroundURL: strings.TrimSpace(req.LoginBackgroundURL),
		PrimaryColor:       strings.TrimSpace(req.PrimaryColor),
		UpdatedBy:          operatorID,
	}
	if err := validateSiteDisplay(siteDisplay); err != nil {
		return dto.SiteDisplayConfigVO{}, err
	}
	afterVO := dto.SiteDisplayConfigVO{
		SiteName:           siteDisplay.SiteName,
		BrowserTitle:       siteDisplay.BrowserTitle,
		LogoURL:            siteDisplay.LogoURL,
		FaviconURL:         siteDisplay.FaviconURL,
		CopyrightText:      siteDisplay.CopyrightText,
		FooterExtraText:    siteDisplay.FooterExtraText,
		LoginTitle:         siteDisplay.LoginTitle,
		LoginSubtitle:      siteDisplay.LoginSubtitle,
		LoginBackgroundURL: siteDisplay.LoginBackgroundURL,
		PrimaryColor:       siteDisplay.PrimaryColor,
	}
	if err := s.configRepo.UpdateSiteDisplay(&siteDisplay, operatorID, mustJSONString(configs.SiteDisplay), mustJSONString(afterVO)); err != nil {
		return dto.SiteDisplayConfigVO{}, err
	}
	return afterVO, nil
}

func validateStorage(config systemmodel.StorageConfig) error {
	if config.DefaultDriver == "" || config.DefaultQuotaGB <= 0 || config.RecycleRetentionDays <= 0 {
		return errs.New(errs.CodeInvalidParams)
	}
	return nil
}

func validateSecurity(config systemmodel.SecurityConfig) error {
	if config.PasswordMinLength < 6 || config.SessionMaxDevices < 1 || config.SessionIdleTimeoutMinutes < 5 || config.VerificationCodeTTLMinutes < 1 || config.EmailCodeRateLimitSeconds < 10 || config.LoginMaxFailures < 1 || config.LoginLockMinutes < 1 || config.InactiveFreezeDays < 0 {
		return errs.New(errs.CodeInvalidParams)
	}
	if !config.RequireUppercase && !config.RequireLowercase && !config.RequireDigit {
		return errs.NewMsg(errs.CodeInvalidParams, "at least one password rule must be enabled")
	}
	if hasIntersection(splitCSVText(config.IPWhitelist), splitCSVText(config.IPBlacklist)) {
		return errs.NewMsg(errs.CodeInvalidParams, "ip whitelist and ip blacklist cannot overlap")
	}
	return nil
}

func validateUpload(config systemmodel.UploadConfig, allowedTypes []string, blockedTypes []string) error {
	if config.MaxFileSizeMB <= 0 || config.ChunkSizeMB <= 0 || config.ChunkThresholdMB <= 0 || config.UserUploadConcurrency <= 0 {
		return errs.New(errs.CodeInvalidParams)
	}
	if config.ChunkSizeMB >= config.ChunkThresholdMB {
		return errs.NewMsg(errs.CodeInvalidParams, "chunk size must be smaller than chunk threshold")
	}
	if config.ChunkThresholdMB > config.MaxFileSizeMB {
		return errs.NewMsg(errs.CodeInvalidParams, "chunk threshold cannot exceed max file size")
	}
	if config.NameConflictPolicy == "" || config.UploadSessionTTLMinutes <= 0 || config.IncompleteUploadCleanupHours <= 0 || config.BatchUploadFileLimit <= 0 {
		return errs.New(errs.CodeInvalidParams)
	}
	if hasIntersection(allowedTypes, blockedTypes) {
		return errs.NewMsg(errs.CodeInvalidParams, "allowed file types and blocked file types cannot overlap")
	}
	return nil
}

func normalizeFileTypes(items []string) []string {
	result := make([]string, 0, len(items))
	seen := make(map[string]struct{}, len(items))
	for _, item := range items {
		value := strings.ToLower(strings.TrimSpace(item))
		value = strings.TrimPrefix(value, ".")
		if value == "" {
			continue
		}
		value = "." + value
		if _, exists := seen[value]; exists {
			continue
		}
		seen[value] = struct{}{}
		result = append(result, value)
	}
	return result
}

func normalizePolicyItems(items []string) []string {
	result := make([]string, 0, len(items))
	seen := make(map[string]struct{}, len(items))
	for _, item := range items {
		value := strings.TrimSpace(item)
		if value == "" {
			continue
		}
		if _, exists := seen[value]; exists {
			continue
		}
		seen[value] = struct{}{}
		result = append(result, value)
	}
	return result
}

func hasIntersection(left []string, right []string) bool {
	if len(left) == 0 || len(right) == 0 {
		return false
	}
	lookup := make(map[string]struct{}, len(left))
	for _, item := range left {
		lookup[item] = struct{}{}
	}
	for _, item := range right {
		if _, exists := lookup[item]; exists {
			return true
		}
	}
	return false
}

func splitCSVText(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return []string{}
	}
	items := strings.Split(raw, ",")
	result := make([]string, 0, len(items))
	for _, item := range items {
		value := strings.TrimSpace(item)
		if value == "" {
			continue
		}
		result = append(result, value)
	}
	return result
}

func validateSiteDisplay(config systemmodel.SiteDisplayConfig) error {
	if config.SiteName == "" || config.BrowserTitle == "" || config.LoginTitle == "" || config.LoginSubtitle == "" || config.PrimaryColor == "" {
		return errs.New(errs.CodeInvalidParams)
	}
	return nil
}

func mustJSONString(v any) string {
	data, err := json.Marshal(v)
	if err != nil {
		return "{}"
	}
	return string(data)
}
