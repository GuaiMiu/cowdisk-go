import { computed, ref } from 'vue'
import { defineStore } from 'pinia'

import { useThemeStore } from '@/app/stores/modules/theme'
import { getStoredLocale, setLocale } from '@/i18n'

import type { AppLocale } from '@/i18n'
import type { UserPreferences } from '@/types/auth'

export const usePreferencesStore = defineStore('preferences', () => {
  const themeStore = useThemeStore()
  const currentLocale = ref<AppLocale>(getStoredLocale())

  const isZhCN = computed(() => currentLocale.value === 'zh-CN')
  const currentTheme = computed(() => themeStore.currentTheme)
  const resolvedTheme = computed(() => themeStore.resolvedTheme)
  const isDark = computed(() => themeStore.isDark)

  const setRuntimeLocale = (locale: AppLocale) => {
    currentLocale.value = locale
    // 运行时语言切换统一从这里走，避免 layout 组件直接持有 i18n 实现细节。
    setLocale(locale)
  }

  const setRuntimeTheme = (theme: 'light' | 'dark' | 'system') => {
    // 主题切换统一委托给主题 store，避免页面层重复拼装运行时逻辑。
    themeStore.setTheme(theme)
  }

  const toggleTheme = () => {
    themeStore.toggleTheme()
  }

  return {
    currentLocale,
    currentTheme,
    isDark,
    isZhCN,
    resolvedTheme,
    setRuntimeLocale,
    setRuntimeTheme,
    toggleTheme,
  }
})


