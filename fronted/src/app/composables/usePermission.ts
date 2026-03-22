import { computed } from 'vue'

import { useAuthStore } from '@/domains/identity/stores/auth'

const normalizePermissions = (permission: string | string[]) => {
  return Array.isArray(permission) ? permission : [permission]
}

const permissionMatch = (grant: string, required: string) => {
  const grantParts = grant.trim().split(':')
  const requiredParts = required.trim().split(':')

  if (grantParts.length !== requiredParts.length) {
    return false
  }

  // 前端权限判断与后端中间件保持一致，支持 *:*:* 这类按段通配。
  return grantParts.every((part, index) => part === '*' || part === requiredParts[index])
}

export const usePermission = () => {
  const authStore = useAuthStore()

  const permissionList = computed(() => authStore.permissions)

  const hasPerm = (permission: string) => {
    return permissionList.value.some((grant) => permissionMatch(grant, permission))
  }

  const hasAnyPerm = (permissions: string[]) => {
    // 按钮级权限通常只要求命中任一动作，避免页面模板里堆砌重复判断。
    return permissions.some((permission) => hasPerm(permission))
  }

  const hasAllPerm = (permissions: string[]) => {
    return permissions.every((permission) => hasPerm(permission))
  }

  const canAccess = (permission?: string | string[]) => {
    if (!permission) {
      return true
    }

    return hasAllPerm(normalizePermissions(permission))
  }

  return {
    canAccess,
    hasAllPerm,
    hasAnyPerm,
    hasPerm,
  }
}


