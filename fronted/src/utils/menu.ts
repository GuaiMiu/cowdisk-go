import type { AdminNavSection } from '@/types/navigation'
import type { AuthMenuItem } from '@/types/auth'
import type { AppIconName } from '@/types/icon'
import { resolveAppIconName } from '@/utils/icon'
import { ROUTE_PATH } from '@/app/router/route-map'

const routePathMap: Record<string, string> = {
  'admin.settings.profile': ROUTE_PATH.settingsProfile,
  'admin.settings.security': ROUTE_PATH.settingsSecurity,
  'admin.settings.sessions': ROUTE_PATH.settingsSessions,
  'admin.settings.preferences': ROUTE_PATH.settingsPreferences,
  'admin.system.users': ROUTE_PATH.systemUsers,
  'admin.system.roles': ROUTE_PATH.systemRoles,
  'admin.system.menus': ROUTE_PATH.systemMenus,
  'admin.system.config': ROUTE_PATH.systemConfig,
  'admin.system.logs': ROUTE_PATH.systemLogs,
  'admin.system.info': ROUTE_PATH.systemInfo,
}

const routeIconMap: Record<string, AppIconName> = {
  'admin.settings.profile': 'user',
  'admin.settings.security': 'roles',
  'admin.settings.sessions': 'monitor-smartphone',
  'admin.settings.preferences': 'settings',
  'admin.system.users': 'user',
  'admin.system.roles': 'users',
  'admin.system.menus': 'menu-tree',
  'admin.system.config': 'settings',
  'admin.system.logs': 'logs',
  'admin.system.info': 'info',
}

const buildPath = (parents: string[], segment: string) => {
  const parts = [...parents, segment].filter(Boolean)
  return `/${parts.join('/')}`
}

const resolveIcon = (item: AuthMenuItem) => {
  // 动态菜单在边界层兼容后端原始 icon 名，进入前端后统一转成项目 token。
  return resolveAppIconName(item.icon, routeIconMap[item.route_name] || 'dashboard')
}

const isAdminNode = (item: AuthMenuItem) => {
  // 后台导航只保留 admin 节点，明确排除 disk 等业务菜单。
  return item.route_name.startsWith('admin.')
}

const flattenPageNodes = (items: AuthMenuItem[], parents: string[] = []): AuthMenuItem[] => {
  const result: AuthMenuItem[] = []

  items
    .slice()
    .sort((left, right) => left.sort - right.sort)
    .forEach((item) => {
      if (!isAdminNode(item)) {
        return
      }

      const nextParents = item.router_path ? [...parents, item.router_path] : parents

      if (item.type === 2) {
        result.push({
          ...item,
          router_path: routePathMap[item.route_name] || buildPath(parents, item.router_path),
        })
      }

      if (item.children?.length) {
        result.push(...flattenPageNodes(item.children, nextParents))
      }
    })

  return result
}

export const mapAuthMenusToNavigation = (menus: AuthMenuItem[]): AdminNavSection[] => {
  const sections: AdminNavSection[] = []

  menus
    .filter(isAdminNode)
    .slice()
    .sort((left, right) => left.sort - right.sort)
    .forEach((catalog) => {
      const items = flattenPageNodes(catalog.children || [], catalog.router_path ? [catalog.router_path] : []).map((item) => ({
        key: item.route_name || String(item.id),
        path: item.router_path.startsWith('/') ? item.router_path : `/${item.router_path}`,
        icon: resolveIcon(item),
        titleKey: '',
        title: item.name,
      }))

      if (items.length === 0) {
        return
      }

      sections.push({
        key: catalog.route_name || String(catalog.id),
        titleKey: '',
        title: catalog.name,
        items,
      } as AdminNavSection)
    })

  return sections
}


