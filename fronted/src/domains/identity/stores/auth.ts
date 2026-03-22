import { computed, ref } from 'vue'
import { defineStore } from 'pinia'

import { getAuthBootstrap, login, logout, verifyLoginEmail, verifyLoginRecoveryCode, verifyLoginTotp } from '@/domains/identity/api/auth'
import type { AuthUser, LoginRequest, VerifyLoginEmailRequest, VerifyLoginRecoveryCodeRequest, VerifyLoginTotpRequest } from '@/types/auth'
import { clearAccessToken, getAccessToken, setAccessToken } from '@/shared/utils/auth'
import { mapAuthMenusToNavigation } from '@/utils/menu'
import { resolveFirstAccessiblePath } from '@/app/router/route-map'

const permissionMatch = (grant: string, required: string) => {
  const grantParts = grant.trim().split(':')
  const requiredParts = required.trim().split(':')

  if (grantParts.length !== requiredParts.length) {
    return false
  }

  // Store 层和路由守卫也要支持通配权限，避免与后端鉴权规则不一致。
  return grantParts.every((part, index) => part === '*' || part === requiredParts[index])
}

export const useAuthStore = defineStore('auth', () => {
  const token = ref(getAccessToken())
  const user = ref<null | Awaited<ReturnType<typeof getAuthBootstrap>>['user']>(null)
  const permissions = ref<string[]>([])
  const menuTree = ref<Awaited<ReturnType<typeof getAuthBootstrap>>['menus']>([])
  const initialized = ref(false)

  const isAuthenticated = computed(() => Boolean(token.value))
  const displayName = computed(() => user.value?.nickname || user.value?.username || 'Admin')
  const navigationSections = computed(() => mapAuthMenusToNavigation(menuTree.value))

  const hasPermission = (permission: string) => {
    return permissions.value.some((grant) => permissionMatch(grant, permission))
  }

  const firstAccessiblePath = computed(() => {
    return resolveFirstAccessiblePath(permissions.value)
  })

  const adminHomePath = computed(() => {
    const firstAdminPage = navigationSections.value.flatMap((section) => section.items)[0]?.path

    // 后台入口优先命中后端返回的动态菜单，避免 /admin 固定跳到写死页面。
    return firstAdminPage || firstAccessiblePath.value
  })

  const loginByPassword = async (payload: LoginRequest) => {
    const data = await login(payload)
    if (data.token && data.user) {
      token.value = data.token
      setAccessToken(data.token)
      user.value = data.user
      initialized.value = false
      await hydrate()
    }
    return data
  }

  const completeLoginByEmail = async (payload: VerifyLoginEmailRequest) => {
    const data = await verifyLoginEmail(payload)
    if (data.token && data.user) {
      token.value = data.token
      setAccessToken(data.token)
      user.value = data.user
      initialized.value = false
      await hydrate()
    }
    return data
  }

  const completeLoginByTotp = async (payload: VerifyLoginTotpRequest) => {
    const data = await verifyLoginTotp(payload)
    if (data.token && data.user) {
      token.value = data.token
      setAccessToken(data.token)
      user.value = data.user
      initialized.value = false
      await hydrate()
    }
    return data
  }

  const completeLoginByRecoveryCode = async (payload: VerifyLoginRecoveryCodeRequest) => {
    const data = await verifyLoginRecoveryCode(payload)
    if (data.token && data.user) {
      token.value = data.token
      setAccessToken(data.token)
      user.value = data.user
      initialized.value = false
      await hydrate()
    }
    return data
  }

  const hydrate = async () => {
    if (!token.value) {
      initialized.value = true
      return
    }

    const bootstrap = await getAuthBootstrap()
    // 初始化上下文合并成一次请求，避免登录后和刷新后再拆分多次接口。
    user.value = bootstrap.user
    permissions.value = bootstrap.permissions
    menuTree.value = bootstrap.menus
    initialized.value = true
  }

  const signOut = async () => {
    if (token.value) {
      try {
        await logout()
      } catch {
        // 忽略退出接口失败，确保本地登录态能被清理。
      }
    }

    token.value = ''
    user.value = null
    permissions.value = []
    menuTree.value = []
    initialized.value = true
    clearAccessToken()
  }

  const updateCurrentUser = (nextUser: AuthUser) => {
    // 资料页局部更新后直接同步 store，避免再额外补一次 bootstrap 请求。
    user.value = nextUser
  }

  return {
    displayName,
    completeLoginByEmail,
    completeLoginByRecoveryCode,
    completeLoginByTotp,
    hydrate,
    hasPermission,
    initialized,
    isAuthenticated,
    loginByPassword,
    menuTree,
    navigationSections,
    firstAccessiblePath,
    adminHomePath,
    permissions,
    signOut,
    token,
    updateCurrentUser,
    user,
  }
})


