import { createRouter, createWebHistory } from 'vue-router'

import NProgress from '@/shared/config/nprogress'
import i18n from '@/i18n'
import { useAuthStore } from '@/domains/identity/stores/auth'

import { ROUTE_PATH } from './route-map'
import { routes } from './routes'

const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes,
  scrollBehavior() {
    // 页面切换时统一回到顶部，便于后台场景连续浏览。
    return { top: 0 }
  },
})

const hydrateAuthContext = async () => {
  const authStore = useAuthStore()

  if (!authStore.isAuthenticated || authStore.initialized) {
    return true
  }

  try {
    // 首次进入时统一补齐用户、权限和菜单，避免守卫与布局看到不同上下文。
    await authStore.hydrate()
    return true
  } catch {
    await authStore.signOut()
    return false
  }
}

const resolveAuthRedirect = (path: string, permission?: string, isPublic?: boolean) => {
  const authStore = useAuthStore()
  const requiresAuth = !isPublic

  if (requiresAuth && !authStore.isAuthenticated) {
    return ROUTE_PATH.login
  }

  if (path === ROUTE_PATH.login && authStore.isAuthenticated) {
    return authStore.firstAccessiblePath
  }

  if (requiresAuth && permission && !authStore.hasPermission(permission)) {
    // 无权限时回退到首个可访问页面，避免把用户卡在空白页。
    return authStore.firstAccessiblePath !== path ? authStore.firstAccessiblePath : ROUTE_PATH.login
  }

  return null
}

router.beforeEach(async (to) => {
  NProgress.start()

  if (!(await hydrateAuthContext())) {
    NProgress.done()
    // 鉴权上下文恢复失败后必须回登录页，不能继续放行目标页面。
    return ROUTE_PATH.login
  }

  const redirectTarget = resolveAuthRedirect(
    to.path,
    typeof to.meta.permission === 'string' ? to.meta.permission : undefined,
    Boolean(to.meta.public),
  )
  if (redirectTarget) {
    NProgress.done()
    return redirectTarget
  }

  return true
})

router.afterEach((to) => {
  NProgress.done()

  if (typeof document === 'undefined') {
    return
  }

  const pageTitle = typeof to.meta.titleKey === 'string'
    ? i18n.global.t(to.meta.titleKey)
    : i18n.global.t('app.name')
  document.title = `${pageTitle} · ${i18n.global.t('app.name')}`
})

router.onError(() => {
  NProgress.done()
})

export default router


