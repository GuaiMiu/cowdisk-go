import type { RouteRecordRaw } from 'vue-router'

import { useAuthStore } from '@/domains/identity/stores/auth'

import { ROUTE_PATH } from '../route-map'

export const adminRoutes: RouteRecordRaw = {
  path: ROUTE_PATH.adminRoot,
  component: () => import('@/app/layouts/admin/AdminLayout.vue'),
  meta: {
    layout: 'admin',
  },
  children: [
    {
      path: '',
      redirect: () => {
        const authStore = useAuthStore()
        return authStore.adminHomePath
      },
    },
    {
      path: 'settings/profile',
      name: 'settings-profile',
      component: () => import('@/domains/identity/views/ProfileSettingsView.vue'),
      meta: {
        permission: 'settings:profile:read',
        titleKey: 'route.settingsProfile',
        sectionKey: 'nav.settings',
      },
    },
    {
      path: 'settings/security',
      name: 'settings-security',
      component: () => import('@/domains/identity/views/SecuritySettingsView.vue'),
      meta: {
        permission: 'settings:security:read',
        titleKey: 'route.settingsSecurity',
        sectionKey: 'nav.settings',
      },
    },
    {
      path: 'settings/sessions',
      name: 'settings-sessions',
      component: () => import('@/domains/identity/views/SessionSettingsView.vue'),
      meta: {
        permission: 'settings:sessions:read',
        titleKey: 'route.settingsSessions',
        sectionKey: 'nav.settings',
      },
    },
    {
      path: 'settings/preferences',
      name: 'settings-preferences',
      component: () => import('@/domains/identity/views/PreferencesSettingsView.vue'),
      meta: {
        permission: 'settings:preferences:read',
        titleKey: 'route.settingsPreferences',
        sectionKey: 'nav.settings',
      },
    },
    {
      path: 'system/users',
      name: 'system-users',
      component: () => import('@/domains/iam/user/views/UserManageView.vue'),
      meta: {
        permission: 'system:user:read',
        titleKey: 'route.users',
        sectionKey: 'nav.system',
      },
    },
    {
      path: 'system/roles',
      name: 'system-roles',
      component: () => import('@/domains/iam/role/views/RoleManageView.vue'),
      meta: {
        permission: 'system:role:read',
        titleKey: 'route.roles',
        sectionKey: 'nav.system',
      },
    },
    {
      path: 'system/menus',
      name: 'system-menus',
      component: () => import('@/domains/iam/menu/views/MenuManageView.vue'),
      meta: {
        permission: 'system:menu:read',
        titleKey: 'route.menus',
        sectionKey: 'nav.system',
      },
    },
    {
      path: 'system/config',
      name: 'system-config',
      component: () => import('@/domains/system/config/views/SystemConfigView.vue'),
      meta: {
        permission: 'system:config:read',
        titleKey: 'route.systemConfig',
        sectionKey: 'nav.system',
      },
    },
    {
      path: 'system/logs',
      name: 'system-logs',
      component: () => import('@/domains/system/logs/views/SystemLogsView.vue'),
      meta: {
        permission: 'system:logs:read',
        titleKey: 'route.systemLogs',
        sectionKey: 'nav.system',
      },
    },
    {
      path: 'system/info',
      name: 'system-info',
      component: () => import('@/domains/system/info/views/SystemInfoView.vue'),
      meta: {
        permission: 'system:info:read',
        titleKey: 'route.systemInfo',
        sectionKey: 'nav.system',
      },
    },
  ],
}
