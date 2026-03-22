<script setup lang="ts">
import { computed, nextTick, ref, useSlots, watch } from 'vue'

import BaseIcon from '@/shared/components/base/BaseIcon.vue'
import AppScrollbar from '@/shared/components/AppScrollbar.vue'

defineProps<{
  title: string
}>()

const open = defineModel<boolean>('open', {
  default: false,
})

const panelRef = ref<HTMLElement | null>(null)
const slots = useSlots()
const hasFooter = computed(() => Boolean(slots.footer))

const closeDialog = () => {
  open.value = false
}

const triggerPrimaryAction = () => {
  const submitButton = panelRef.value?.querySelector<HTMLButtonElement>('button[type="submit"]:not(:disabled)')
  submitButton?.click()
}

const handleKeydown = (event: KeyboardEvent) => {
  if (event.key === 'Escape') {
    // Esc 统一关闭当前弹窗，避免各业务弹窗重复绑定全局事件。
    event.preventDefault()
    closeDialog()
    return
  }

  if (event.key !== 'Enter' || event.shiftKey || event.ctrlKey || event.altKey || event.metaKey || event.isComposing) {
    return
  }

  const target = event.target as HTMLElement | null
  const tagName = target?.tagName
  const editable = target?.isContentEditable

  if (editable || tagName === 'TEXTAREA' || tagName === 'BUTTON') {
    return
  }

  // Enter 统一触发主提交按钮，让表单型弹窗保持一致的键盘操作体验。
  event.preventDefault()
  triggerPrimaryAction()
}

watch(
  open,
  async (value) => {
    if (!value) {
      return
    }

    await nextTick()
    panelRef.value?.focus()
  },
)
</script>

<template>
  <transition name="dialog-fade">
    <div v-if="open" class="base-dialog">
      <div class="base-dialog__mask" @click="open = false" />
      <div ref="panelRef" class="base-dialog__panel" tabindex="-1" @keydown="handleKeydown">
        <header class="base-dialog__header">
          <h3>{{ title }}</h3>
          <button type="button" class="base-dialog__close" @click="closeDialog">
            <BaseIcon name="close" :size="16" :stroke-width="1.9" />
          </button>
        </header>
        <main class="base-dialog__main">
          <!-- main 容器负责高度约束，滚动组件只接管中间可滚动区域。 -->
          <AppScrollbar axis="y" class="base-dialog__scroll-area">
            <div class="base-dialog__body">
              <slot />
            </div>
          </AppScrollbar>
        </main>
        <footer v-if="hasFooter" class="base-dialog__footer">
          <slot name="footer" />
        </footer>
      </div>
    </div>
  </transition>
</template>

<style scoped>
.base-dialog {
  position: fixed;
  inset: 0;
  z-index: 80;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 32px;
}

.base-dialog__mask {
  position: absolute;
  inset: 0;
  background: var(--color-fill-mask-strong);
}

.base-dialog__panel {
  position: relative;
  width: min(760px, 100%);
  max-height: calc(100dvh - 64px);
  min-height: 0;
  border: 1px solid var(--color-border);
  border-radius: var(--radius-lg);
  background: var(--color-surface);
  box-shadow: var(--shadow-dropdown);
  overflow: hidden;
  display: flex;
  flex-direction: column;
}

.base-dialog__panel:focus {
  outline: none;
}

.base-dialog__header {
  flex: none;
  padding: var(--space-5) var(--space-6);
  border-bottom: 1px solid var(--color-border);
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.base-dialog__header h3 {
  min-width: 0;
  font-size: 18px;
  font-weight: 700;
}

.base-dialog__close {
  width: 36px;
  height: 36px;
  border: none;
  border-radius: 999px;
  background: transparent;
  color: var(--color-text-muted);
  display: inline-flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
  transition:
    background-color var(--transition-base),
    color var(--transition-base);
}

.base-dialog__close:hover {
  background: var(--color-surface-muted);
  color: var(--color-text);
}

.base-dialog__main {
  display: flex;
  flex-direction: column;
  flex: 1;
  min-height: 0;
  overflow: hidden;
}

.base-dialog__scroll-area {
  flex: 1;
  min-height: 0;
}

.base-dialog__body {
  padding: var(--space-6);
}

.base-dialog__footer {
  flex: none;
  padding: var(--space-4) var(--space-6) var(--space-6);
  border-top: 1px solid var(--color-border);
  background: var(--color-surface);
}

.dialog-fade-enter-active,
.dialog-fade-leave-active {
  transition: opacity var(--transition-base);
}

.dialog-fade-enter-from,
.dialog-fade-leave-to {
  opacity: 0;
}

@media (max-width: 768px) {
  .base-dialog {
    align-items: flex-end;
    padding: 12px;
  }

  .base-dialog__panel {
    width: 100%;
    max-height: calc(100dvh - 24px);
    border-radius: 22px 22px 16px 16px;
    box-shadow: var(--shadow-dropdown);
  }

  .base-dialog__header {
    padding: 14px 16px;
  }

  .base-dialog__header h3 {
    min-width: 0;
    font-size: 16px;
    line-height: 1.4;
  }

  .base-dialog__body {
    padding: 16px;
  }

  .base-dialog__footer {
    padding: 12px 16px 16px;
  }
}
</style>


