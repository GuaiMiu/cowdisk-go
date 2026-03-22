package handler

import (
	"errors"
	"strings"

	"github.com/go-playground/validator/v10"
)

func resolveSystemBindError(err error) string {
	var validationErrs validator.ValidationErrors
	if errors.As(err, &validationErrs) {
		return mapSystemValidationMessage(validationErrs[0])
	}
	if strings.Contains(err.Error(), "invalid character") {
		return "invalid request body"
	}
	return "invalid params"
}

func mapSystemValidationMessage(fieldErr validator.FieldError) string {
	switch fieldErr.Field() {
	case "DefaultDriver":
		return "default driver is invalid"
	case "DefaultQuotaGB":
		return "default quota is invalid"
	case "RecycleRetentionDays":
		return "recycle retention days is invalid"
	case "PasswordMinLength":
		return "password min length is invalid"
	case "SessionMaxDevices":
		return "session max devices is invalid"
	case "LoginMaxFailures":
		return "login max failures is invalid"
	case "LoginLockMinutes":
		return "login lock minutes is invalid"
	case "MaxFileSizeMB":
		return "max file size is invalid"
	case "ChunkSizeMB":
		return "chunk size is invalid"
	case "ChunkThresholdMB":
		return "chunk threshold is invalid"
	case "UserUploadConcurrency":
		return "user upload concurrency is invalid"
	case "AllowedFileTypes":
		return "allowed file types is invalid"
	case "BlockedFileTypes":
		return "blocked file types is invalid"
	case "NameConflictPolicy":
		return "name conflict policy is invalid"
	case "UploadSessionTTLMinutes":
		return "upload session ttl is invalid"
	case "IncompleteUploadCleanupHours":
		return "incomplete upload cleanup hours is invalid"
	case "BatchUploadFileLimit":
		return "batch upload file limit is invalid"
	case "SiteName":
		return "site name is invalid"
	case "LoginTitle":
		return "login title is invalid"
	case "LoginSubtitle":
		return "login subtitle is invalid"
	case "LogoURL":
		return "logo url is invalid"
	default:
		return "invalid params"
	}
}
