<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

import { usePreferencesStore } from '@/domains/identity/stores/preferences'
import { useAuthStore } from '@/domains/identity/stores/auth'
import Breadcrumbs from '@/shared/components/Breadcrumbs.vue'
import BaseButton from '@/shared/components/base/BaseButton.vue'
import BaseDropdown from '@/shared/components/base/BaseDropdown.vue'
import BaseIcon from '@/shared/components/base/BaseIcon.vue'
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
  // 网盘头部沿用统一折叠语义，减少不同布局的交互割裂。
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
  // 语言切换继续通过偏好 store 处理，避免布局层直接耦合 i18n 细节。
  preferencesStore.setRuntimeLocale(nextLocale)
}

const selectLocale = (nextLocale: 'zh-CN' | 'en-US', close: () => void) => {
  changeLocale(nextLocale)
  close()
}

const cycleTheme = () => {
  // 网盘区域同样只保留深浅两档切换。
  preferencesStore.setRuntimeTheme(preferencesStore.currentTheme === 'dark' ? 'light' : 'dark')
}
</script>

<template>
  <header class="drive-header">
    <div class="drive-header__start">
      <BaseButton
        size="sm"
        type="text"
        :aria-label="props.sidebarCollapsed ? t('header.expand') : t('header.collapse')"
        @click="emit('toggle-sidebar')"
      >
        <BaseIcon :name="sidebarToggleIcon" :size="18" />
      </BaseButton>

      <div class="drive-header__breadcrumb">
        <Breadcrumbs :compact="props.isMobile" :items="props.breadcrumbs" />
      </div>
    </div>

    <div class="drive-header__end">
      <div class="drive-header__workspace">
        <span class="drive-header__workspace-dot" />
        <span>{{ t('header.driveWorkspace') }}</span>
      </div>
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
          <div class="drive-header__locale-menu">
            <button
              class="drive-header__locale-menu-item"
              :class="{ 'is-active': preferencesStore.isZhCN }"
              type="button"
              @click="selectLocale('zh-CN', close)"
            >
              简体中文
            </button>
            <button
              class="drive-header__locale-menu-item"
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
          role: t('header.driveWorkspace'),
          email: authStore.user?.email || '',
        }"
      />
    </div>
  </header>
</template>

<style scoped>
.drive-header {
  position: sticky;
  top: 0;
  z-index: 10;
  min-height: var(--app-shell-header-min-height);
  padding: var(--app-shell-header-padding-y) var(--app-shell-padding-x);
  border-bottom: 1px solid var(--color-border);
  background:
    linear-gradient(180deg, color-mix(in srgb, var(--color-surface-overlay) 92%, transparent) 0%, var(--color-surface-overlay) 100%);
  backdrop-filter: blur(14px);
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--app-shell-header-gap);
}

.drive-header__start,
.drive-header__end {
  display: flex;
  align-items: center;
  gap: 10px;
}

.drive-header__breadcrumb {
  min-width: 0;
}

.drive-header__workspace {
  padding: 0 12px;
  min-height: 36px;
  border: 1px solid var(--color-border);
  border-radius: 999px;
  background: var(--color-surface-soft);
  color: var(--color-text-muted);
  display: inline-flex;
  align-items: center;
  gap: 8px;
  font-size: 13px;
  font-weight: 600;
}

.drive-header__workspace-dot {
  width: 8px;
  height: 8px;
  border-radius: 999px;
  background: var(--color-success);
  box-shadow: 0 0 0 4px color-mix(in srgb, var(--color-success) 16%, transparent);
}

.drive-header__locale-menu {
  display: flex;
  flex-direction: column;
  padding: 8px;
  min-width: max-content;
}

.drive-header__locale-menu-item {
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

.drive-header__locale-menu-item:hover,
.drive-header__locale-menu-item.is-active {
  background: var(--color-surface-soft);
}

@media (max-width: 768px) {
  .drive-header {
    padding: var(--space-4) var(--app-shell-padding-x-mobile);
  }

  .drive-header__start {
    min-width: 0;
    flex: 1;
  }

  .drive-header__breadcrumb {
    flex: 1;
    min-width: 0;
  }

  .drive-header__workspace {
    display: none;
  }
}
</style>
