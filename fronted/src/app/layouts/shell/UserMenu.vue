<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'

import BaseAvatar from '@/shared/components/base/BaseAvatar.vue'
import BaseDropdown from '@/shared/components/base/BaseDropdown.vue'
import BaseIcon from '@/shared/components/base/BaseIcon.vue'
import { useAuthStore } from '@/domains/identity/stores/auth'
import { ROUTE_PATH } from '@/app/router/route-map'

interface UserProfile {
  email: string
  name: string
  role: string
}

defineProps<{
  user: UserProfile
}>()

const { t } = useI18n()
const authStore = useAuthStore()
const route = useRoute()
const router = useRouter()

const isAdminLayout = computed(() => route.meta.layout === 'admin')
const quickEntryLabel = computed(() => (isAdminLayout.value ? t('userMenu.backToDrive') : t('userMenu.account')))
const quickEntryIcon = computed(() => (isAdminLayout.value ? 'files' : 'settings'))

const logoutAndRedirect = async (close: () => void) => {
  await authStore.signOut()
  close()
  await router.replace(ROUTE_PATH.login)
}

const openAccountSettings = async (close: () => void) => {
  close()
  // 后台里提供返回网盘入口；网盘里则进入后台首个有权限页面。
  await router.push(isAdminLayout.value ? authStore.firstAccessiblePath : authStore.adminHomePath)
}
</script>

<template>
  <BaseDropdown content-class="user-menu__dropdown" placement="bottom-end">
    <template #trigger="{ open }">
      <span class="user-menu__trigger" :class="{ 'is-open': open }">
        <BaseAvatar :name="user.name" :size="38" />
        <span class="user-menu__copy">
          <strong>{{ user.name }}</strong>
          <small>{{ user.role }}</small>
        </span>
        <BaseIcon class="user-menu__chevron" name="chevron-down" :size="16" />
      </span>
    </template>

    <template #default="{ close }">
      <div class="user-menu__content">
        <div class="user-menu__profile">
          <BaseAvatar :name="user.name" :size="44" />
          <div>
            <strong>{{ user.name }}</strong>
            <p>{{ user.email }}</p>
          </div>
        </div>
        <button class="user-menu__item" type="button" @click="openAccountSettings(close)">
          <BaseIcon :name="quickEntryIcon" :size="16" />
          {{ quickEntryLabel }}
        </button>
        <button class="user-menu__item is-danger" type="button" @click="logoutAndRedirect(close)">
          <BaseIcon name="close" :size="16" />
          {{ t('userMenu.logout') }}
        </button>
      </div>
    </template>
  </BaseDropdown>
</template>

<style scoped>
.user-menu__trigger {
  padding: 6px;
  border: 1px solid var(--color-border);
  border-radius: 16px;
  background: var(--color-surface-overlay);
  display: inline-flex;
  align-items: center;
  gap: 12px;
  transition:
    border-color var(--transition-base),
    box-shadow var(--transition-base),
    background-color var(--transition-base);
}

.user-menu__trigger.is-open,
.user-menu__trigger:hover {
  border-color: var(--color-border-strong);
  box-shadow: var(--shadow-soft);
}

.user-menu__copy {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
}

.user-menu__copy strong {
  font-size: 14px;
  font-weight: 700;
}

.user-menu__copy small {
  color: var(--color-text-muted);
  font-size: 12px;
}

.user-menu__chevron {
  color: var(--color-text-subtle);
}

.user-menu__content {
  display: flex;
  flex-direction: column;
  padding: 8px;
}

.user-menu__dropdown {
  min-width: 220px;
}

.user-menu__profile {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 12px;
  border-bottom: 1px solid var(--color-border);
  margin-bottom: 6px;
}

.user-menu__profile strong {
  display: block;
  font-size: 14px;
}

.user-menu__profile p {
  margin-top: 4px;
  color: var(--color-text-muted);
  font-size: 13px;
}

.user-menu__item {
  min-height: 42px;
  padding: 0 12px;
  border: none;
  border-radius: 12px;
  background: transparent;
  color: var(--color-text);
  display: inline-flex;
  align-items: center;
  gap: 10px;
  text-align: left;
  font-size: 14px;
  cursor: pointer;
}

.user-menu__item:hover {
  background: var(--color-surface-soft);
}

.user-menu__item.is-danger {
  color: var(--color-danger);
}

.user-menu__trigger {
  padding: 2px;
  border-radius: 999px;
  gap: 0;
}

.user-menu__copy,
.user-menu__chevron {
  display: none;
}
</style>


