<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

import { usePreferencesStore } from '@/domains/identity/stores/preferences'
import Breadcrumbs from '@/shared/components/Breadcrumbs.vue'
import BaseButton from '@/shared/components/base/BaseButton.vue'
import BaseDropdown from '@/shared/components/base/BaseDropdown.vue'
import BaseIcon from '@/shared/components/base/BaseIcon.vue'
import { useAuthStore } from '@/domains/identity/stores/auth'

import UserMenu from '@/app/layouts/shell/UserMenu.vue'

import type { BreadcrumbItem } from '@/types/navigation'

const props = defineProps<{
  breadcrumbs: BreadcrumbItem[]
  isMobile: boolean
  sidebarCollapsed: boolean
}>()

const emit = defineEmits<{
  (event: 'toggle-sidebar'): void
}>()

const { t } = useI18n()
const authStore = useAuthStore()
const preferencesStore = usePreferencesStore()

const sidebarToggleIcon = computed(() => {
  // 移动端菜单完全隐藏时统一使用 menu 图标，桌面端保留折叠语义图标。
  if (props.isMobile) {
    return 'menu'
  }

  return props.sidebarCollapsed ? 'sidebar-expand' : 'sidebar-collapse'
})

const themeIcon = computed(() => {
  return preferencesStore.currentTheme === 'dark' ? 'moon' : 'sun'
})

const themeAriaLabel = computed(() => {
  return preferencesStore.currentTheme === 'dark' ? t('header.themeDark') : t('header.themeLight')
})

const localeAriaLabel = computed(() => {
  return preferencesStore.isZhCN ? t('header.languageZhCn') : t('header.languageEnUs')
})

const changeLocale = (nextLocale: 'zh-CN' | 'en-US') => {
  // 顶栏只触发偏好动作，不再直接依赖 i18n 运行时实现。
  preferencesStore.setRuntimeLocale(nextLocale)
}

const selectLocale = (nextLocale: 'zh-CN' | 'en-US', close: () => void) => {
  changeLocale(nextLocale)
  close()
}

const cycleTheme = () => {
  // 暂时只保留深浅两档切换，避免 system 模式和显式主题混用带来认知负担。
  preferencesStore.setRuntimeTheme(preferencesStore.currentTheme === 'dark' ? 'light' : 'dark')
}
</script>

<template>
  <header class="app-header">
    <div class="app-header__start">
      <BaseButton
        size="sm"
        type="text"
        :aria-label="props.sidebarCollapsed ? t('header.expand') : t('header.collapse')"
        @click="emit('toggle-sidebar')"
      >
        <BaseIcon :name="sidebarToggleIcon" :size="18" />
      </BaseButton>
      <div class="app-header__breadcrumb">
        <Breadcrumbs :compact="props.isMobile" :items="props.breadcrumbs" />
      </div>
    </div>

    <div class="app-header__end">
      <BaseButton size="sm" type="text" :aria-label="themeAriaLabel" @click="cycleTheme">
        <BaseIcon :name="themeIcon" :size="18" />
      </BaseButton>
      <BaseDropdown placement="bottom-center">
        <template #trigger>
          <BaseButton size="sm" type="text" :aria-label="localeAriaLabel">
            <BaseIcon name="languages" :size="18" />
          </BaseButton>
        </template>

        <template #default="{ close }">
          <div class="app-header__locale-menu">
            <button
              class="app-header__locale-menu-item"
              :class="{ 'is-active': preferencesStore.isZhCN }"
              type="button"
              @click="selectLocale('zh-CN', close)"
            >
              简体中文
            </button>
            <button
              class="app-header__locale-menu-item"
              :class="{ 'is-active': !preferencesStore.isZhCN }"
              type="button"
              @click="selectLocale('en-US', close)"
            >
              English
            </button>
          </div>
        </template>
      </BaseDropdown>
      <BaseButton size="sm" type="text" :aria-label="t('header.notifications')">
        <BaseIcon name="bell" :size="18" />
      </BaseButton>
      <UserMenu
        :user="{
          name: authStore.displayName,
          role: 'Authenticated Admin',
          email: authStore.user?.email || '',
        }"
      />
    </div>
  </header>
</template>

<style scoped>
.app-header {
  position: sticky;
  top: 0;
  z-index: 10;
  min-height: var(--app-shell-header-min-height);
  padding: var(--app-shell-header-padding-y) var(--app-shell-padding-x);
  border-bottom: 1px solid var(--color-border);
  background: var(--color-surface-overlay);
  backdrop-filter: blur(10px);
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--app-shell-header-gap);
}

.app-header__start,
.app-header__end {
  display: flex;
  align-items: center;
  gap: 16px;
}

.app-header__breadcrumb {
  min-width: 0;
}

.app-header__locale-menu {
  display: flex;
  flex-direction: column;
  padding: 8px;
  min-width: max-content;
}

.app-header__locale-menu-item {
  min-height: 40px;
  padding: 0 12px;
  border: none;
  border-radius: 12px;
  background: transparent;
  color: var(--color-text);
  text-align: left;
  font-size: 14px;
  cursor: pointer;
}

.app-header__locale-menu-item:hover,
.app-header__locale-menu-item.is-active {
  background: var(--color-surface-soft);
}

@media (max-width: 768px) {
  .app-header {
    padding: var(--space-4) var(--app-shell-padding-x-mobile);
  }

  .app-header__start {
    min-width: 0;
    flex: 1;
  }

  .app-header__breadcrumb {
    flex: 1;
    min-width: 0;
  }
}
</style>


