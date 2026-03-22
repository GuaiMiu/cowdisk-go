import { getRequest } from '@/shared/api/request'
import type { SystemInfoPayload } from '@/types/system'

export const getSystemInfo = async () => {
  return getRequest<SystemInfoPayload>('/system/info')
}


