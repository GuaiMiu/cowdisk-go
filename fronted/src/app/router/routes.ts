import type { RouteRecordRaw } from 'vue-router'

import { useAuthStore } from '@/domains/identity/stores/auth'

import { adminRoutes } from './modules/admin'
import { driveRoutes } from './modules/drive'
import { ROUTE_PATH } from './route-map'

export const routes: RouteRecordRaw[] = [
  {
    path: ROUTE_PATH.root,
    meta: {
      public: true,
    },
    redirect: () => {
      const authStore = useAuthStore()
      // 根路径只做首页分发，不承载具体布局。
      return authStore.isAuthenticated ? authStore.firstAccessiblePath : ROUTE_PATH.login
    },
  },
  {
    path: ROUTE_PATH.login,
    name: 'login',
    component: () => import('@/domains/identity/views/LoginView.vue'),
    meta: {
      titleKey: 'route.login',
      public: true,
    },
  },
  {
    path: ROUTE_PATH.register,
    name: 'register',
    component: () => import('@/domains/identity/views/RegisterView.vue'),
    meta: {
      titleKey: 'route.register',
      public: true,
    },
  },
  {
    path: ROUTE_PATH.forgotPassword,
    name: 'forgot-password',
    component: () => import('@/domains/identity/views/ForgotPasswordView.vue'),
    meta: {
      titleKey: 'route.forgotPassword',
      public: true,
    },
  },
  adminRoutes,
  driveRoutes,
  {
    path: '/:pathMatch(.*)*',
    name: 'not-found',
    component: () => import('@/app/errors/views/NotFoundView.vue'),
    meta: {
      titleKey: 'route.notFound',
      public: true,
    },
  },
]


