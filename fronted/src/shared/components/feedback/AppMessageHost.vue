<script setup lang="ts">
import BaseIcon from '@/shared/components/base/BaseIcon.vue'
import { feedbackState, message } from '@/shared/utils/feedback'

import type { FeedbackTone } from '@/types/feedback'

// 统一 message 的状态图标映射，避免宿主组件散落条件判断。
const toneIconMap: Record<FeedbackTone, 'alert-circle' | 'check' | 'help' | 'warning'> = {
  error: 'alert-circle',
  info: 'help',
  success: 'check',
  warning: 'warning',
}
</script>

<template>
  <div class="app-message-host">
    <transition-group name="message-slide" tag="div">
      <article
        v-for="item in feedbackState.messages"
        :key="item.id"
        class="app-message"
        :class="`is-${item.tone}`"
        @click="message.close(item.id)"
      >
        <span class="app-message__icon">
          <BaseIcon :name="toneIconMap[item.tone]" :size="16" :stroke-width="2" />
        </span>
        <span class="app-message__text">{{ item.text }}</span>
        <button
          type="button"
          class="app-message__close"
          aria-label="Close message"
          @click.stop="message.close(item.id)"
        >
          <BaseIcon name="close" :size="14" :stroke-width="1.9" />
        </button>
      </article>
    </transition-group>
  </div>
</template>

<style scoped>
.app-message-host {
  position: fixed;
  top: 20px;
  left: 50%;
  transform: translateX(-50%);
  z-index: 120;
  pointer-events: none;
}

.app-message {
  min-width: 280px;
  max-width: min(480px, calc(100vw - 32px));
  margin-bottom: 10px;
  padding: 12px 14px;
  border: 1px solid var(--color-border);
  border-radius: 16px;
  background: var(--color-surface-elevated);
  box-shadow: var(--shadow-card);
  color: var(--color-text);
  display: grid;
  grid-template-columns: auto minmax(0, 1fr) auto;
  align-items: center;
  gap: 12px;
  pointer-events: auto;
  cursor: pointer;
}

.app-message.is-success {
  border-color: var(--color-success-border);
  background: var(--color-success-soft);
}

.app-message.is-error {
  border-color: var(--color-danger-border);
  background: var(--color-danger-soft);
}

.app-message.is-warning {
  border-color: var(--color-warning-border);
  background: var(--color-warning-soft);
}

.app-message.is-info {
  border-color: var(--color-info-border);
  background: var(--color-info-soft);
}

.app-message__icon {
  width: 28px;
  height: 28px;
  border-radius: 999px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  background: color-mix(in srgb, var(--color-surface) 72%, transparent);
}

.app-message__text {
  min-width: 0;
  font-size: var(--font-size-sm);
  font-weight: var(--font-weight-medium);
  overflow-wrap: anywhere;
}

.app-message__close {
  width: 28px;
  height: 28px;
  border: none;
  border-radius: 999px;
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

.app-message__close:hover {
  background: var(--color-fill-hover);
  color: var(--color-text);
}

.message-slide-enter-active,
.message-slide-leave-active {
  transition:
    opacity var(--transition-base),
    transform var(--transition-base);
}

.message-slide-enter-from,
.message-slide-leave-to {
  opacity: 0;
  transform: translateY(-8px);
}
</style>


