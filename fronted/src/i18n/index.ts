import { createI18n } from 'vue-i18n'

import enUS from './messages/en-US'
import zhCN from './messages/zh-CN'

const STORAGE_KEY = 'cowdisk.locale'
export type AppLocale = 'zh-CN' | 'en-US'

export const getStoredLocale = (): AppLocale => {
  if (typeof window === 'undefined') {
    return 'zh-CN'
  }

  return (window.localStorage.getItem(STORAGE_KEY) as AppLocale | null) || 'zh-CN'
}

const i18n = createI18n({
  legacy: false,
  locale: getStoredLocale(),
  fallbackLocale: 'en-US',
  messages: {
    'en-US': enUS,
    'zh-CN': zhCN,
  },
})

export const setLocale = (locale: AppLocale) => {
  i18n.global.locale.value = locale
  if (typeof window !== 'undefined') {
    window.localStorage.setItem(STORAGE_KEY, locale)
  }
}

export default i18n


