export const ROUTE_PATH = {
  // 根入口与公开页面。
  root: '/',
  login: '/login',
  register: '/register',
  forgotPassword: '/forgot-password',

  // 管理后台入口统一收口到 /admin 下。
  adminRoot: '/admin',

  // 网盘主应用统一收口到 /drive 下，避免与其他顶级页面命名冲突。
  driveRoot: '/drive',
  driveFiles: '/drive/files',
  driveSharedLinks: '/drive/shared-links',
  driveRecycleBin: '/drive/recycle-bin',

  // 后台二级页面继续保留语义化路径。
  settingsProfile: '/admin/settings/profile',
  settingsSecurity: '/admin/settings/security',
  settingsSessions: '/admin/settings/sessions',
  settingsPreferences: '/admin/settings/preferences',
  systemUsers: '/admin/system/users',
  systemRoles: '/admin/system/roles',
  systemMenus: '/admin/system/menus',
  systemConfig: '/admin/system/config',
  systemLogs: '/admin/system/logs',
  systemInfo: '/admin/system/info',
} as const

export const SECTION_HOME_PATH: Record<string, string> = {
  'nav.drive': ROUTE_PATH.driveFiles,
  'nav.settings': ROUTE_PATH.settingsProfile,
  'nav.system': ROUTE_PATH.systemUsers,
}

export const FIRST_ACCESSIBLE_ROUTE_ORDER = [
  { path: ROUTE_PATH.driveFiles, permission: 'disk:file:read' },
  { path: ROUTE_PATH.driveSharedLinks, permission: 'disk:share:read' },
  { path: ROUTE_PATH.driveRecycleBin, permission: 'disk:trash:read' },
  { path: ROUTE_PATH.settingsProfile, permission: 'settings:profile:read' },
  { path: ROUTE_PATH.settingsSecurity, permission: 'settings:security:read' },
  { path: ROUTE_PATH.settingsSessions, permission: 'settings:sessions:read' },
  { path: ROUTE_PATH.settingsPreferences, permission: 'settings:preferences:read' },
  { path: ROUTE_PATH.systemUsers, permission: 'system:user:read' },
  { path: ROUTE_PATH.systemRoles, permission: 'system:role:read' },
  { path: ROUTE_PATH.systemMenus, permission: 'system:menu:read' },
  { path: ROUTE_PATH.systemConfig, permission: 'system:config:read' },
  { path: ROUTE_PATH.systemLogs, permission: 'system:logs:read' },
  { path: ROUTE_PATH.systemInfo, permission: 'system:info:read' },
] as const

export const resolveFirstAccessiblePath = (permissions: string[]) => {
  // 默认入口按产品优先级顺序决策，避免再受后台菜单结构影响。
  const matchedRoute = FIRST_ACCESSIBLE_ROUTE_ORDER.find((item) => permissions.some((grant) => {
    const grantParts = grant.trim().split(':')
    const requiredParts = item.permission.trim().split(':')

    if (grantParts.length !== requiredParts.length) {
      return false
    }

    return grantParts.every((part, index) => part === '*' || part === requiredParts[index])
  }))

  return matchedRoute?.path || ROUTE_PATH.login
}
