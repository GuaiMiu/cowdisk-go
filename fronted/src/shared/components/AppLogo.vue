<script setup lang="ts">
import { useI18n } from 'vue-i18n'

import { useAuthStore } from '@/domains/identity/stores/auth'

const props = withDefaults(
  defineProps<{
    compact?: boolean
    to?: string
  }>(),
  {
    compact: false,
    to: '',
  },
)

const authStore = useAuthStore()
const { t } = useI18n()
</script>

<template>
  <RouterLink
    class="app-logo"
    :class="{ 'is-compact': props.compact }"
    :to="props.to || authStore.firstAccessiblePath"
  >
    <span class="app-logo__mark">C</span>
    <span class="app-logo__copy" :class="{ 'is-compact': props.compact }">
      <strong>{{ t('app.name') }}</strong>
      <small>{{ t('app.tagline') }}</small>
    </span>
  </RouterLink>
</template>

<style scoped>
.app-logo {
  position: relative;
  width: 100%;
  min-height: var(--sidebar-track-width);
  display: flex;
  align-items: center;
  color: inherit;
  text-decoration: none;
  min-width: 0;
}

.app-logo__mark {
  position: absolute;
  top: 50%;
  left: 0;
  width: var(--sidebar-track-width);
  height: var(--sidebar-track-width);
  border-radius: var(--radius-sm);
  background: var(--color-fill-inverse);
  color: var(--color-text-inverse);
  display: flex;
  align-items: center;
  justify-content: center;
  font-weight: 800;
  letter-spacing: 0.04em;
  box-shadow: var(--shadow-inverse-inset);
  transform: translate3d(0, -50%, 0);
  transition:
    left 320ms cubic-bezier(0.22, 1, 0.36, 1),
    transform 320ms cubic-bezier(0.22, 1, 0.36, 1);
}

.app-logo.is-compact .app-logo__mark {
  left: 50%;
  transform: translate3d(-50%, -50%, 0);
}

.app-logo__copy {
  /* 文案改为绝对定位，只做透明度和位移动画，避免触发布局重排。 */
  position: absolute;
  top: 50%;
  left: calc(var(--sidebar-track-width) + var(--sidebar-label-gap));
  right: 0;
  display: flex;
  flex-direction: column;
  gap: 2px;
  overflow: hidden;
  white-space: nowrap;
  transform: translate3d(0, -50%, 0);
  transition:
    opacity 180ms ease 72ms,
    transform 320ms cubic-bezier(0.22, 1, 0.36, 1);
}

.app-logo__copy.is-compact {
  opacity: 0;
  transform: translate3d(8px, -50%, 0);
  pointer-events: none;
  transition:
    opacity 120ms ease,
    transform 180ms cubic-bezier(0.4, 0, 1, 1);
}

.app-logo__copy strong {
  font-size: var(--font-size-md);
  font-weight: var(--font-weight-semibold);
  letter-spacing: -0.01em;
}

.app-logo__copy small {
  color: var(--color-text-muted);
  font-size: var(--font-size-xs);
  line-height: 1.4;
}
</style>


