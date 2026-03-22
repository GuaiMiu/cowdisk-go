import { computed, ref } from 'vue'
import { defineStore } from 'pinia'

import { applyTheme, getStoredTheme, persistTheme } from '@/shared/utils/theme'

import type { AppTheme } from '@/shared/utils/theme'

export const useThemeStore = defineStore('theme', () => {
  const currentTheme = ref<AppTheme>(getStoredTheme())
  const resolvedTheme = computed<'dark' | 'light'>(() => {
    if (typeof window === 'undefined' || typeof window.matchMedia !== 'function') {
      return currentTheme.value === 'dark' ? 'dark' : 'light'
    }
    if (currentTheme.value === 'system') {
      return window.matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light'
    }
    return currentTheme.value
  })
  const isDark = computed(() => resolvedTheme.value === 'dark')

  const setTheme = (theme: AppTheme) => {
    currentTheme.value = theme
    applyTheme(theme)
    persistTheme(theme)
  }

  const toggleTheme = () => {
    // 快捷切换只在深浅两档间切换，system 视当前解析结果决定下一档。
    setTheme(resolvedTheme.value === 'dark' ? 'light' : 'dark')
  }

  return {
    currentTheme,
    isDark,
    resolvedTheme,
    setTheme,
    toggleTheme,
  }
})


