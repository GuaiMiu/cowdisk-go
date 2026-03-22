import { getRequest, patchRequest } from '@/shared/api/request'
import type {
  SecurityConfigPayload,
  SiteDisplayConfigPayload,
  StorageConfigPayload,
  SystemConfigPayload,
  UploadConfigPayload,
} from '@/types/system'

export const getSystemConfig = async () => {
  return getRequest<SystemConfigPayload>('/system/config')
}

export const updateStorageConfig = async (payload: StorageConfigPayload) => {
  return patchRequest<StorageConfigPayload>('/system/config/storage', payload)
}

export const updateSecurityConfig = async (payload: SecurityConfigPayload) => {
  return patchRequest<SecurityConfigPayload>('/system/config/security', payload)
}

export const updateUploadConfig = async (payload: UploadConfigPayload) => {
  return patchRequest<UploadConfigPayload>('/system/config/upload', payload)
}

export const updateSiteDisplayConfig = async (payload: SiteDisplayConfigPayload) => {
  return patchRequest<SiteDisplayConfigPayload>('/system/config/site-display', payload)
}
