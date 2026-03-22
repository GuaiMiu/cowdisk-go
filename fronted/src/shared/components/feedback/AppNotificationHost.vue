<script setup lang="ts">
import BaseIcon from '@/shared/components/base/BaseIcon.vue'
import { feedbackState, notification } from '@/shared/utils/feedback'

import type { FeedbackTone } from '@/types/feedback'

// 通知和 message 共用一套状态图标语义，降低反馈组件的视觉割裂。
const toneIconMap: Record<FeedbackTone, 'alert-circle' | 'check' | 'help' | 'warning'> = {
  error: 'alert-circle',
  info: 'help',
  success: 'check',
  warning: 'warning',
}
</script>

<template>
  <div class="app-notification-host">
    <transition-group name="notification-slide" tag="div" class="app-notification-host__list">
      <article
        v-for="item in feedbackState.notifications"
        :key="item.id"
        class="app-notification"
        :class="`is-${item.tone}`"
      >
        <div class="app-notification__head">
          <div class="app-notification__title-wrap">
            <span class="app-notification__icon">
              <BaseIcon :name="toneIconMap[item.tone]" :size="16" :stroke-width="2" />
            </span>
            <strong>{{ item.title }}</strong>
          </div>
          <button type="button" class="app-notification__close" @click="notification.close(item.id)">
            <BaseIcon name="close" :size="14" :stroke-width="1.9" />
          </button>
        </div>
        <p v-if="item.description">{{ item.description }}</p>
      </article>
    </transition-group>
  </div>
</template>

<style scoped>
.app-notification-host {
  position: fixed;
  top: 20px;
  right: 20px;
  z-index: 119;
  width: min(372px, calc(100vw - 32px));
}

.app-notification-host__list {
  width: 100%;
}

.app-notification {
  width: 100%;
  margin-bottom: 12px;
  padding: 16px;
  border: 1px solid var(--color-border);
  border-radius: 18px;
  background: var(--color-surface-elevated);
  box-shadow: var(--shadow-soft);
}

.app-notification.is-success {
  border-color: var(--color-success-border);
}

.app-notification.is-error {
  border-color: var(--color-danger-border);
}

.app-notification.is-warning {
  border-color: var(--color-warning-border);
}

.app-notification__head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
}

.app-notification__title-wrap {
  min-width: 0;
  display: inline-flex;
  align-items: center;
  gap: 10px;
}

.app-notification__icon {
  width: 28px;
  height: 28px;
  border-radius: 999px;
  background: var(--color-surface-soft);
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex: none;
}

.app-notification__head strong {
  font-size: 14px;
  min-width: 0;
  overflow-wrap: anywhere;
}

.app-notification__close {
  width: 28px;
  height: 28px;
  border: none;
  border-radius: 50%;
  background: transparent;
  color: var(--color-text-subtle);
  display: inline-flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
  transition:
    background-color var(--transition-base),
    color var(--transition-base);
}

.app-notification__close:hover {
  background: var(--color-surface-soft);
  color: var(--color-text);
}

.app-notification p {
  margin-top: 8px;
  color: var(--color-text-muted);
  font-size: 13px;
  line-height: 1.6;
  overflow-wrap: anywhere;
}

.notification-slide-enter-active,
.notification-slide-leave-active {
  transition:
    opacity var(--transition-base),
    transform var(--transition-base);
}

.notification-slide-enter-from,
.notification-slide-leave-to {
  opacity: 0;
  transform: translateX(10px);
}
</style>


