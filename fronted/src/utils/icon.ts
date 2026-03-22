import type { AppIconName } from '@/types/icon'

const legacyIconMap: Record<string, AppIconName> = {
  bell: 'bell',
  calendar: 'calendar-range',
  'calendar-range': 'calendar-range',
  check: 'check',
  chevrondown: 'chevron-down',
  'chevron-down': 'chevron-down',
  chevronleft: 'chevron-left',
  'chevron-left': 'chevron-left',
  chevronright: 'chevron-right',
  'chevron-right': 'chevron-right',
  dashboard: 'dashboard',
  folder: 'files',
  'folder-kanban': 'files',
  files: 'files',
  'folder-tree': 'menu-tree',
  info: 'info',
  logs: 'logs',
  menutree: 'menu-tree',
  menu: 'sidebar-expand',
  panel: 'sidebar-collapse',
  'panel-left-close': 'sidebar-collapse',
  'panel-left-open': 'sidebar-expand',
  'layout-dashboard': 'dashboard',
  search: 'search',
  settings: 'settings',
  settings2: 'settings',
  share: 'share',
  share2: 'share',
  'shield-check': 'roles',
  roles: 'roles',
  trash: 'trash',
  trash2: 'trash',
  users: 'users',
}

const normalizeIconKey = (name: string) =>
  name
    .trim()
    .replace(/[_\s]+/g, '-')
    .replace(/([a-z0-9])([A-Z])/g, '$1-$2')
    .toLowerCase()

export const resolveAppIconName = (name?: string | null, fallback: AppIconName = 'help'): AppIconName => {
  if (!name) {
    return fallback
  }

  // 在菜单、按钮等边界层兼容旧 icon 名，内部统一收口到项目 token。
  return legacyIconMap[normalizeIconKey(name)] || fallback
}


