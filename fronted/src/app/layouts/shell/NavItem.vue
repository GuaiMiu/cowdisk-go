<script setup lang="ts">
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'

import BaseIcon from '@/shared/components/base/BaseIcon.vue'
import type { AdminNavItem } from '@/types/navigation'

const props = defineProps<{
  collapsed: boolean
  item: AdminNavItem
}>()

const route = useRoute()
const { t } = useI18n()
</script>

<template>
  <RouterLink
    class="nav-item"
    :class="{ 'is-active': route.path === props.item.path, 'is-collapsed': props.collapsed }"
    :to="props.item.path"
  >
    <span class="nav-item__icon">
      <BaseIcon :name="props.item.icon" :size="18" />
    </span>
    <span class="nav-item__content" :class="{ 'is-collapsed': props.collapsed }">
      <span class="nav-item__label">
        {{ props.item.titleKey ? t(props.item.titleKey) : props.item.title }}
      </span>
      <span v-if="props.item.badge" class="nav-item__badge">
        {{ props.item.badge }}
      </span>
    </span>
  </RouterLink>
</template>

<style scoped>
.nav-item {
  position: relative;
  min-height: var(--sidebar-track-width);
  width: 100%;
  padding: 0 var(--sidebar-inner-padding-inline);
  border: 1px solid transparent;
  border-radius: var(--sidebar-item-radius);
  color: var(--color-text-muted);
  display: block;
  overflow: hidden;
  text-decoration: none;
  transition:
    background-color var(--transition-base),
    border-color var(--transition-base),
    color var(--transition-base),
    width 320ms cubic-bezier(0.22, 1, 0.36, 1);
}

.nav-item.is-collapsed {
  width: var(--sidebar-track-width);
  padding-inline: 0;
}

.nav-item:hover {
  border-color: var(--color-border);
  color: var(--color-text);
}

.nav-item.is-active {
  background: var(--color-surface-soft);
  border-color: var(--color-border);
  color: var(--color-text);
  box-shadow: var(--shadow-pressed);
}

.nav-item__icon {
  position: absolute;
  top: 50%;
  left: var(--sidebar-inner-padding-inline);
  width: var(--sidebar-icon-size);
  height: var(--sidebar-icon-size);
  display: inline-flex;
  align-items: center;
  justify-content: center;
  transform: translate3d(0, -50%, 0);
  transition:
    left 320ms cubic-bezier(0.22, 1, 0.36, 1),
    transform 320ms cubic-bezier(0.22, 1, 0.36, 1);
}

.nav-item.is-collapsed .nav-item__icon {
  left: 50%;
  transform: translate3d(-50%, -50%, 0);
}

.nav-item__content {
  /* 文案脱离常规布局，只做透明度与位移动画。 */
  position: absolute;
  top: 50%;
  left: var(--sidebar-track-width);
  right: var(--sidebar-inner-padding-inline);
  display: flex;
  align-items: center;
  gap: var(--sidebar-label-gap);
  overflow: hidden;
  white-space: nowrap;
  transform: translate3d(0, -50%, 0);
  transition:
    opacity 180ms ease 72ms,
    transform 320ms cubic-bezier(0.22, 1, 0.36, 1);
  opacity: 1;
}

.nav-item__content.is-collapsed {
  opacity: 0;
  transform: translate3d(8px, -50%, 0);
  pointer-events: none;
  transition:
    opacity 120ms ease,
    transform 180ms cubic-bezier(0.4, 0, 1, 1);
}

.nav-item__label {
  flex: 1 1 auto;
  font-size: 14px;
  font-weight: 600;
  line-height: 1.4;
  min-width: 0;
  overflow: hidden;
  white-space: nowrap;
  text-overflow: ellipsis;
}

.nav-item__badge {
  flex: 0 0 auto;
  min-width: 24px;
  height: 24px;
  border-radius: 999px;
  background: var(--color-badge-bg);
  color: var(--color-badge-text);
  display: inline-flex;
  align-items: center;
  justify-content: center;
  font-size: 12px;
  font-weight: 700;
}
</style>


