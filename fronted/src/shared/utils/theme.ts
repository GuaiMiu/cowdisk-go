import { loadString, saveString } from '@/shared/utils/storage'

export type AppTheme = 'dark' | 'light' | 'system'

const THEME_STORAGE_KEY = 'cowdisk.app.theme'
let mediaQuery: MediaQueryList | null = null
let removeSystemThemeListener: (() => void) | null = null

const isTheme = (value: string): value is AppTheme => {
  return value === 'light' || value === 'dark' || value === 'system'
}

export const getStoredTheme = (): AppTheme => {
  const theme = loadString(THEME_STORAGE_KEY, 'system')
  return isTheme(theme) ? theme : 'system'
}

const getSystemTheme = (): 'dark' | 'light' => {
  if (typeof window === 'undefined' || typeof window.matchMedia !== 'function') {
    return 'light'
  }

  mediaQuery = window.matchMedia('(prefers-color-scheme: dark)')
  return mediaQuery.matches ? 'dark' : 'light'
}

const syncDocumentTheme = (theme: 'dark' | 'light') => {
  if (typeof document === 'undefined') {
    return
  }

  document.documentElement.dataset.theme = theme
  document.documentElement.style.colorScheme = theme
}

const bindSystemTheme = () => {
  if (typeof window === 'undefined' || typeof window.matchMedia !== 'function') {
    return
  }

  mediaQuery = window.matchMedia('(prefers-color-scheme: dark)')
  const onChange = (event: MediaQueryListEvent) => {
    // 跟随系统时实时同步系统主题切换，避免刷新后才生效。
    syncDocumentTheme(event.matches ? 'dark' : 'light')
  }

  if (typeof mediaQuery.addEventListener === 'function') {
    mediaQuery.addEventListener('change', onChange)
    removeSystemThemeListener = () => mediaQuery?.removeEventListener('change', onChange)
    return
  }

  mediaQuery.addListener(onChange)
  removeSystemThemeListener = () => mediaQuery?.removeListener(onChange)
}

const unbindSystemTheme = () => {
  removeSystemThemeListener?.()
  removeSystemThemeListener = null
}

export const applyTheme = (theme: AppTheme) => {
  if (theme === 'system') {
    syncDocumentTheme(getSystemTheme())
    bindSystemTheme()
    return
  }

  unbindSystemTheme()
  // 主题统一挂到根节点，组件只消费 token，不再各自判断浅深色。
  syncDocumentTheme(theme)
}

export const persistTheme = (theme: AppTheme) => {
  saveString(THEME_STORAGE_KEY, theme)
}

export const initializeTheme = () => {
  applyTheme(getStoredTheme())
}


