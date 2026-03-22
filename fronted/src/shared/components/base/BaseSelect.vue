<script setup lang="ts">
import { computed, nextTick, ref, watch } from 'vue'

import AppScrollbar from '@/shared/components/AppScrollbar.vue'
import BaseIcon from '@/shared/components/base/BaseIcon.vue'
import { useOverlayPanel } from '@/shared/composables/useOverlayPanel'

interface OptionItem {
  label: string
  value: string | number
}

const modelValue = defineModel<string | number>({
  default: '',
})

const props = withDefaults(
  defineProps<{
    disabled?: boolean
    fullWidth?: boolean
    invalid?: boolean
    options: OptionItem[]
    placement?: 'bottom' | 'bottom-start' | 'bottom-center' | 'bottom-end' | 'top' | 'top-start' | 'top-center' | 'top-end'
    placeholder?: string
  }>(),
  {
    disabled: false,
    fullWidth: true,
    // Select 默认优先贴触发器下边缘展开，空间不足时再由底层自动翻面。
    placement: 'bottom-start',
    placeholder: '请选择',
  },
)

const selectedOption = computed(() => {
  return props.options.find((option) => option.value === modelValue.value) || null
})
const selectedIndex = computed(() => props.options.findIndex((option) => option.value === modelValue.value))
const activeIndex = ref(-1)
const optionRefs = ref<HTMLButtonElement[]>([])

const {
  closePanel,
  open,
  openPanel,
  panelRef,
  resolvedPlacement,
  rootRef,
  togglePanel,
} = useOverlayPanel({
  disabled: computed(() => props.disabled),
  placement: computed(() => props.placement),
})

const clampIndex = (index: number) => {
  if (props.options.length === 0) {
    return -1
  }

  return Math.max(0, Math.min(index, props.options.length - 1))
}

const syncActiveIndex = (preferredIndex = selectedIndex.value) => {
  activeIndex.value = clampIndex(preferredIndex >= 0 ? preferredIndex : 0)
}

const focusOption = async (index: number) => {
  const nextIndex = clampIndex(index)

  if (nextIndex < 0) {
    return
  }

  activeIndex.value = nextIndex
  await nextTick()
  optionRefs.value[nextIndex]?.focus()
  optionRefs.value[nextIndex]?.scrollIntoView({ block: 'nearest' })
}

const selectOption = (option: OptionItem) => {
  // 选项点击后立即同步值并关闭面板，保持筛选和表单交互一致。
  modelValue.value = option.value
  closePanel()
  syncActiveIndex(props.options.findIndex((item) => item.value === option.value))
}

const handleTriggerKeydown = async (event: KeyboardEvent) => {
  if (props.disabled) {
    return
  }

  if (event.key === 'Tab') {
    closePanel()
    return
  }

  if (event.key === 'Escape') {
    closePanel()
    return
  }

  if (event.key === 'Enter' || event.key === ' ') {
    event.preventDefault()

    if (!open.value) {
      openPanel()
      syncActiveIndex()
      await focusOption(activeIndex.value)
      return
    }

    if (activeIndex.value >= 0) {
      const activeOption = props.options[activeIndex.value]

      if (activeOption) {
        selectOption(activeOption)
      }
    }
    return
  }

  if (event.key === 'ArrowDown') {
    event.preventDefault()

    if (!open.value) {
      openPanel()
      syncActiveIndex()
      await focusOption(activeIndex.value)
      return
    }

    await focusOption(activeIndex.value + 1)
    return
  }

  if (event.key === 'ArrowUp') {
    event.preventDefault()

    if (!open.value) {
      openPanel()
      syncActiveIndex(selectedIndex.value >= 0 ? selectedIndex.value : props.options.length - 1)
      await focusOption(activeIndex.value)
      return
    }

    await focusOption(activeIndex.value - 1)
    return
  }

  if (event.key === 'Home' && open.value) {
    event.preventDefault()
    await focusOption(0)
    return
  }

  if (event.key === 'End' && open.value) {
    event.preventDefault()
    await focusOption(props.options.length - 1)
  }
}

const handleOptionKeydown = async (event: KeyboardEvent, index: number) => {
  if (event.key === 'Escape') {
    closePanel()
    await nextTick()
    rootRef.value?.querySelector<HTMLButtonElement>('.base-select__trigger')?.focus()
    return
  }

  if (event.key === 'Tab') {
    closePanel()
    return
  }

  if (event.key === 'ArrowDown') {
    event.preventDefault()
    await focusOption(index + 1)
    return
  }

  if (event.key === 'ArrowUp') {
    event.preventDefault()
    await focusOption(index - 1)
    return
  }

  if (event.key === 'Home') {
    event.preventDefault()
    await focusOption(0)
    return
  }

  if (event.key === 'End') {
    event.preventDefault()
    await focusOption(props.options.length - 1)
  }
}

watch(open, (value) => {
  if (value) {
    syncActiveIndex()
  } else {
    activeIndex.value = -1
  }
})

watch(
  () => props.options,
  () => {
    optionRefs.value = []
    syncActiveIndex()
  },
  { deep: true },
)
</script>

<template>
  <div
    ref="rootRef"
    class="base-select"
    :class="{
      'is-disabled': props.disabled,
      'is-full-width': props.fullWidth,
      'is-invalid': props.invalid,
      'is-open': open,
      'is-top': resolvedPlacement.side === 'top',
    }"
  >
    <button
      class="base-select__trigger"
      :disabled="props.disabled"
      type="button"
      @click="togglePanel"
      @keydown="handleTriggerKeydown"
    >
      <span class="base-select__value">
        <span class="base-select__label" :class="{ 'is-placeholder': !selectedOption }">
          {{ selectedOption?.label || props.placeholder }}
        </span>
      </span>
      <BaseIcon class="base-select__icon" :class="{ 'is-open': open }" name="chevron-down" :size="16" />
    </button>

    <transition name="select-fade">
      <div v-if="open" ref="panelRef" class="base-select__dropdown">
        <AppScrollbar axis="y" class="base-select__scrollbar">
          <button
            v-for="(option, index) in props.options"
            :ref="(element) => { if (element) optionRefs[index] = element as HTMLButtonElement }"
            :key="option.value"
            class="base-select__option"
            :class="{ 'is-active': activeIndex === index, 'is-selected': option.value === modelValue }"
            type="button"
            @click="selectOption(option)"
            @keydown="handleOptionKeydown($event, index)"
          >
            <span class="base-select__option-label">{{ option.label }}</span>
            <span class="base-select__option-check" :class="{ 'is-visible': option.value === modelValue }">
              <BaseIcon name="check" :size="14" />
            </span>
          </button>
        </AppScrollbar>
      </div>
    </transition>
  </div>
</template>

<style scoped>
.base-select {
  position: relative;
  display: inline-block;
  width: auto;
  max-width: 100%;
}

.base-select.is-full-width {
  display: block;
  width: 100%;
}

.base-select__trigger {
  width: auto;
  min-width: 112px;
  min-height: 42px;
  padding: 0 12px 0 14px;
  border: 1px solid var(--color-border);
  border-radius: var(--radius-sm);
  background: var(--color-surface);
  color: var(--color-text);
  display: inline-flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  cursor: pointer;
  transition:
    border-color var(--transition-base),
    box-shadow var(--transition-base),
    background-color var(--transition-base);
}

.base-select.is-full-width .base-select__trigger {
  width: 100%;
}

.base-select__trigger:hover {
  border-color: var(--color-border-strong);
  background: var(--color-surface-soft);
}

.base-select.is-open .base-select__trigger,
.base-select__trigger:focus-visible {
  border-color: var(--color-border-strong);
  box-shadow:
    0 0 0 4px var(--color-focus-ring),
    var(--shadow-focus);
  outline: none;
}

.base-select.is-invalid .base-select__trigger {
  border-color: color-mix(in srgb, var(--color-danger) 72%, var(--color-surface) 28%);
  box-shadow: 0 0 0 4px color-mix(in srgb, var(--color-danger) 18%, transparent);
}

.base-select.is-invalid .base-select__trigger:focus-visible,
.base-select.is-invalid.is-open .base-select__trigger {
  border-color: var(--color-danger);
  box-shadow: 0 0 0 4px var(--color-danger-ring);
}

.base-select.is-disabled .base-select__trigger {
  opacity: 0.55;
  cursor: not-allowed;
}

.base-select__value {
  min-width: 0;
  flex: 1;
}

.base-select__label {
  display: block;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  text-align: left;
  font-size: var(--font-size-md);
  font-weight: var(--font-weight-medium);
}

.base-select__label.is-placeholder {
  color: var(--color-text-muted);
}

.base-select__icon {
  color: var(--color-text-muted);
  transition: transform var(--transition-base);
}

.base-select__icon.is-open {
  transform: rotate(180deg);
}

.base-select__dropdown {
  position: absolute;
  top: calc(100% + 8px);
  left: 0;
  min-width: 100%;
  width: 100%;
  max-width: min(320px, calc(100vw - 32px));
  border: 1px solid var(--color-border);
  border-radius: 14px;
  background: var(--color-surface-overlay);
  box-shadow: var(--shadow-dropdown);
  z-index: 40;
  overflow: hidden;
}

.base-select.is-top .base-select__dropdown {
  top: auto;
  bottom: calc(100% + 8px);
}

.base-select__scrollbar {
  max-height: min(280px, 40vh);
}

.base-select__option {
  width: 100%;
  min-height: 40px;
  padding: 0 14px;
  border: none;
  background: transparent;
  color: var(--color-text);
  display: inline-flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  font-size: var(--font-size-md);
  cursor: pointer;
  transition: background-color var(--transition-base), color var(--transition-base);
}

.base-select__option:hover {
  background: var(--color-fill-soft);
}

.base-select__option.is-active {
  background: var(--color-fill-strong);
}

.base-select__option.is-selected {
  background: var(--color-fill-selected);
  color: var(--color-text);
  font-weight: var(--font-weight-semibold);
}

.base-select__option-label {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.base-select__option-check {
  width: 16px;
  height: 16px;
  color: var(--color-text);
  opacity: 0;
  flex: none;
}

.base-select__option-check.is-visible {
  opacity: 1;
}

.select-fade-enter-active,
.select-fade-leave-active {
  transition: opacity var(--transition-base), transform var(--transition-base);
}

.select-fade-enter-from,
.select-fade-leave-to {
  opacity: 0;
  transform: translateY(-4px);
}
</style>


