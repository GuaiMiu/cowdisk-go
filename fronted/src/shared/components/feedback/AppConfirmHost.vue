<script setup lang="ts">
import AppScrollbar from '@/shared/components/AppScrollbar.vue'
import BaseButton from '@/shared/components/base/BaseButton.vue'
import { confirmState, resolveConfirm } from '@/shared/utils/confirm'
</script>

<template>
  <transition name="confirm-fade">
    <div v-if="confirmState.open" class="app-confirm-host">
      <div class="app-confirm-host__mask" @click="resolveConfirm(false)" />
      <section class="app-confirm-host__panel">
        <h3>{{ confirmState.title }}</h3>
        <AppScrollbar v-if="confirmState.description" axis="y" class="app-confirm-host__body">
          <!-- 长文案确认框需要限制高度，避免内容直接撑满屏幕。 -->
          <p>{{ confirmState.description }}</p>
        </AppScrollbar>
        <div class="app-confirm-host__actions">
          <BaseButton type="default" @click="resolveConfirm(false)">{{ confirmState.cancelText }}</BaseButton>
          <BaseButton type="primary" @click="resolveConfirm(true)">{{ confirmState.confirmText }}</BaseButton>
        </div>
      </section>
    </div>
  </transition>
</template>

<style scoped>
.app-confirm-host {
  position: fixed;
  inset: 0;
  z-index: 121;
}

.app-confirm-host__mask {
  position: absolute;
  inset: 0;
  background: var(--color-fill-mask-strong);
}

.app-confirm-host__panel {
  position: relative;
  width: min(100%, 420px);
  max-height: min(calc(100vh - 96px), 560px);
  margin: 20vh auto 0;
  padding: 24px;
  border: 1px solid var(--color-border);
  border-radius: 24px;
  background: var(--color-surface-elevated);
  box-shadow: var(--shadow-panel);
  display: flex;
  flex-direction: column;
}

.app-confirm-host__panel h3 {
  font-size: 18px;
  font-weight: 700;
}

.app-confirm-host__body {
  max-height: min(40vh, 240px);
  margin-top: 10px;
}

.app-confirm-host__body p {
  color: var(--color-text-muted);
  line-height: 1.7;
  white-space: pre-wrap;
}

.app-confirm-host__actions {
  display: flex;
  justify-content: flex-end;
  gap: 12px;
  margin-top: 24px;
}

.confirm-fade-enter-active,
.confirm-fade-leave-active {
  transition: opacity var(--transition-base);
}

.confirm-fade-enter-from,
.confirm-fade-leave-to {
  opacity: 0;
}
</style>


