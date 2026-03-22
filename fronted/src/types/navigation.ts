import type { AppIconName } from './icon'

export interface AdminNavItem {
  icon: AppIconName
  key: string
  path: string
  titleKey: string
  badge?: string
  title?: string
}

export interface AdminNavSection {
  items: AdminNavItem[]
  key: string
  titleKey: string
  title?: string
}

export interface BreadcrumbItem {
  label: string
  to?: string
}


