<script setup lang="ts">
import { computed } from 'vue'

import AppScrollbar from '@/shared/components/AppScrollbar.vue'
import { useOverlayPanel } from '@/shared/composables/useOverlayPanel'
import type { OverlayPlacement } from '@/shared/composables/useOverlayPanel'

const props = withDefaults(
  defineProps<{
    contentClass?: string
    placement?: OverlayPlacement
  }>(),
  {
    contentClass: '',
    placement: 'bottom-center',
  },
)

const {
  closePanel,
  open,
  panelRef,
  resolvedPlacement,
  rootRef,
  togglePanel,
} = useOverlayPanel({
  disabled: computed(() => false),
  placement: computed(() => props.placement),
})

const contentClassName = computed(() => [
  'base-dropdown__content',
  `is-${resolvedPlacement.value.side}`,
  props.contentClass,
])

const panelStyle = computed<Record<string, string>>(() => {
  const { align, side } = resolvedPlacement.value
  const style: Record<string, string> = {
    '--dropdown-base-transform': 'translate3d(0, 0, 0)',
    '--dropdown-enter-transform': 'translate3d(0, -4px, 0)',
  }

  if (side === 'bottom') {
    style.top = 'calc(100% + 12px)'
    style['--dropdown-enter-transform'] = align === 'center'
      ? 'translate3d(-50%, -4px, 0)'
      : 'translate3d(0, -4px, 0)'
  }

  if (side === 'top') {
    style.bottom = 'calc(100% + 12px)'
    style['--dropdown-enter-transform'] = align === 'center'
      ? 'translate3d(-50%, 4px, 0)'
      : 'translate3d(0, 4px, 0)'
  }

  if (side === 'right') {
    style.left = 'calc(100% + 12px)'
    style['--dropdown-enter-transform'] = align === 'center'
      ? 'translate3d(-4px, -50%, 0)'
      : 'translate3d(-4px, 0, 0)'
  }

  if (side === 'left') {
    style.right = 'calc(100% + 12px)'
    style['--dropdown-enter-transform'] = align === 'center'
      ? 'translate3d(4px, -50%, 0)'
      : 'translate3d(4px, 0, 0)'
  }

  if (side === 'bottom' || side === 'top') {
    if (align === 'start') {
      style.left = '0'
    }

    if (align === 'end') {
      style.right = '0'
    }

    if (align === 'center') {
      style.left = '50%'
      style['--dropdown-base-transform'] = 'translate3d(-50%, 0, 0)'
    }
  }

  if (side === 'left' || side === 'right') {
    if (align === 'start') {
      style.top = '0'
    }

    if (align === 'end') {
      style.bottom = '0'
    }

    if (align === 'center') {
      style.top = '50%'
      style['--dropdown-base-transform'] = 'translate3d(0, -50%, 0)'
    }
  }

  return style
})

defineExpose({
  closeDropdown: closePanel,
})
</script>

<template>
  <div ref="rootRef" class="base-dropdown">
    <div class="base-dropdown__trigger" @click="togglePanel">
      <slot name="trigger" :open="open" />
    </div>
    <transition name="dropdown-fade">
      <div v-if="open" ref="panelRef" :class="contentClassName" :style="panelStyle">
        <AppScrollbar axis="y" class="base-dropdown__scrollbar">
          <slot :close="closePanel" />
        </AppScrollbar>
      </div>
    </transition>
  </div>
</template>

<style scoped>
.base-dropdown {
  position: relative;
  display: inline-flex;
  flex: none;
}

.base-dropdown__trigger {
  width: auto;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
}

.base-dropdown__content {
  position: absolute;
  max-height: min(420px, 70vh);
  border: 1px solid var(--color-border);
  border-radius: 16px;
  background: var(--color-surface-overlay);
  box-shadow: var(--shadow-dropdown);
  backdrop-filter: blur(12px);
  z-index: 30;
  overflow: hidden;
  transform: var(--dropdown-base-transform);
}

.base-dropdown__scrollbar {
  max-height: min(420px, 70vh);
}

.dropdown-fade-enter-active,
.dropdown-fade-leave-active {
  transition:
    opacity var(--transition-base),
    transform var(--transition-base);
}

.dropdown-fade-enter-from,
.dropdown-fade-leave-to {
  opacity: 0;
  transform: var(--dropdown-enter-transform);
}
</style>


