<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'

import type { CSSProperties } from 'vue'

import BaseButton from '@/shared/components/base/BaseButton.vue'
import BaseIcon from '@/shared/components/base/BaseIcon.vue'
import AppScrollbar from '@/shared/components/AppScrollbar.vue'
import { useOverlayPanel } from '@/shared/composables/useOverlayPanel'
import { addCalendarMonths, createRelativeDateRange, formatDateValue, getMonthStart } from '@/shared/utils/date'

type DateRangeValue = [string, string] | null

interface CalendarCell {
  dateString: string
  day: number
  disabled: boolean
  inCurrentMonth: boolean
}

const modelValue = defineModel<DateRangeValue>({
  default: null,
})

const props = withDefaults(
  defineProps<{
    disabled?: boolean
    fullWidth?: boolean
    invalid?: boolean
    max?: string
    min?: string
    placeholder?: string
  }>(),
  {
    disabled: false,
    fullWidth: true,
    invalid: false,
    max: '',
    min: '',
    placeholder: '',
  },
)

const { locale, t } = useI18n()

const PANEL_GAP = 8
const VIEWPORT_GAP = 16

const panelReady = ref(false)
const panelStyle = ref<CSSProperties>({
  // 初始态就使用最终的水平定位方式，避免首次挂载时出现横向补间动画。
  '--picker-base-transform': 'translate3d(0, 0, 0)',
  '--picker-enter-transform': 'translate3d(0, -4px, 0)',
} as CSSProperties)

const anchorMonth = ref(getMonthStart(modelValue.value?.[0]))
const draftStart = ref<string | null>(modelValue.value?.[0] || null)
const draftEnd = ref<string | null>(modelValue.value?.[1] || null)
const hoverDate = ref('')

const {
  closePanel,
  open,
  openPanel,
  panelRef,
  resolvedPlacement,
  rootRef,
  syncPlacement,
} = useOverlayPanel({
  disabled: computed(() => props.disabled),
  placement: computed(() => 'bottom-center'),
})

const displayPlaceholder = computed(() => props.placeholder || t('dateRangePicker.placeholder'))
const monthFormatter = computed(() => new Intl.DateTimeFormat(locale.value, { year: 'numeric', month: 'long' }))

const selectedLabel = computed(() => {
  if (!modelValue.value?.[0] && !modelValue.value?.[1]) {
    return ''
  }

  if (modelValue.value?.[0] && modelValue.value?.[1]) {
    return t('dateRangePicker.rangeValue', { start: modelValue.value[0], end: modelValue.value[1] })
  }

  return t('dateRangePicker.startOnly', { start: modelValue.value?.[0] || '' })
})

const weekdayLabels = computed(() => {
  const formatter = new Intl.DateTimeFormat(locale.value, { weekday: 'short' })
  const firstMonday = new Date(2024, 0, 1)

  return Array.from({ length: 7 }, (_, index) => formatter.format(new Date(2024, 0, firstMonday.getDate() + index)))
})

const panelMonths = computed(() => {
  const firstMonth = anchorMonth.value
  const secondMonth = addCalendarMonths(firstMonth, 1)

  return [
    {
      key: monthKey(firstMonth),
      label: monthFormatter.value.format(firstMonth),
      cells: buildMonthCells(firstMonth),
    },
    {
      key: monthKey(secondMonth),
      label: monthFormatter.value.format(secondMonth),
      cells: buildMonthCells(secondMonth),
    },
  ]
})

const rangePreview = computed<[string, string] | null>(() => {
  const endCandidate = draftEnd.value || hoverDate.value

  if (!draftStart.value || !endCandidate) {
    return null
  }

  return draftStart.value <= endCandidate
    ? [draftStart.value, endCandidate]
    : [endCandidate, draftStart.value]
})

function todayKey() {
  return formatDateValue(new Date())
}

function monthKey(date: Date) {
  return `${date.getFullYear()}-${String(date.getMonth() + 1).padStart(2, '0')}`
}

function clamp(value: number, min: number, max: number) {
  if (min > max) {
    return min
  }

  return Math.min(Math.max(value, min), max)
}

function buildMonthCells(monthDate: Date) {
  const firstDay = new Date(monthDate.getFullYear(), monthDate.getMonth(), 1)
  const firstWeekday = (firstDay.getDay() + 6) % 7
  const firstCellDate = new Date(monthDate.getFullYear(), monthDate.getMonth(), 1 - firstWeekday)

  return Array.from({ length: 42 }, (_, index): CalendarCell => {
    const cellDate = new Date(firstCellDate)
    cellDate.setDate(firstCellDate.getDate() + index)
    const dateString = formatDateValue(cellDate)

    return {
      dateString,
      day: cellDate.getDate(),
      disabled: isDateDisabled(dateString),
      inCurrentMonth: cellDate.getMonth() === monthDate.getMonth(),
    }
  })
}

function isDateDisabled(dateString: string) {
  if (props.min && dateString < props.min) {
    return true
  }

  if (props.max && dateString > props.max) {
    return true
  }

  return false
}

function isSameDate(left: string | null | undefined, right: string | null | undefined) {
  return Boolean(left) && Boolean(right) && left === right
}

function isSelected(dateString: string) {
  return isSameDate(dateString, draftStart.value) || isSameDate(dateString, draftEnd.value)
}

function isInRange(dateString: string) {
  if (!rangePreview.value) {
    return false
  }

  const [start, end] = rangePreview.value
  return dateString >= start && dateString <= end
}

function resetDraft(value: DateRangeValue) {
  draftStart.value = value?.[0] || null
  draftEnd.value = value?.[1] || null
  hoverDate.value = ''
  anchorMonth.value = getMonthStart(value?.[0])
}

async function handleOpenPanel() {
  resetDraft(modelValue.value)
  panelReady.value = false
  await openPanel()
}

async function handleTogglePanel() {
  if (open.value) {
    closePanel()
    hoverDate.value = ''
    return
  }

  await handleOpenPanel()
}

function selectDate(dateString: string) {
  if (isDateDisabled(dateString)) {
    return
  }

  // 已有完整范围时重新开始一轮选择，减少额外“清空再选”的操作。
  if (!draftStart.value || draftEnd.value) {
    draftStart.value = dateString
    draftEnd.value = null
    hoverDate.value = ''
    return
  }

  if (dateString < draftStart.value) {
    draftEnd.value = draftStart.value
    draftStart.value = dateString
  } else {
    draftEnd.value = dateString
  }
}

function clearSelection() {
  draftStart.value = null
  draftEnd.value = null
  hoverDate.value = ''
  modelValue.value = null
  anchorMonth.value = getMonthStart(null)
}

function setToday() {
  const today = todayKey()
  draftStart.value = today
  draftEnd.value = today
  anchorMonth.value = getMonthStart(today)
}

function setRelativeRange(daysBack: number) {
  const range = createRelativeDateRange(daysBack)
  draftStart.value = range.startDate
  draftEnd.value = range.endDate
  anchorMonth.value = getMonthStart(range.startDate)
}

function applySelection() {
  if (!draftStart.value || !draftEnd.value) {
    return
  }

  // 统一由确认动作提交范围，避免用户在切换月份或观察预览时被迫提前关闭。
  modelValue.value = [draftStart.value, draftEnd.value]
  closePanel()
}

async function handleTriggerKeydown(event: KeyboardEvent) {
  if (props.disabled) {
    return
  }

  if (event.key === 'Enter' || event.key === ' ') {
    event.preventDefault()
    await handleTogglePanel()
    return
  }

  if (event.key === 'ArrowDown' && !open.value) {
    event.preventDefault()
    await handleOpenPanel()
    return
  }

  if (event.key === 'Escape') {
    closePanel()
  }
}

watch(
  modelValue,
  (value) => {
    if (!open.value) {
      resetDraft(value)
    }
  },
  { deep: true },
)

watch(anchorMonth, async () => {
  if (open.value) {
    // 切月后重新计算浮层高度，避免移动端或上翻场景出现遮挡。
    await syncPanelPosition()
  }
})

async function syncPanelPosition() {
  if (!open.value || !rootRef.value) {
    return
  }

  await syncPlacement()
  await nextTick()

  if (!rootRef.value || !panelRef.value) {
    return
  }

  const anchorRect = rootRef.value.getBoundingClientRect()
  const panelRect = panelRef.value.getBoundingClientRect()
  const viewportHeight = window.innerHeight
  const viewportWidth = window.innerWidth
  const spaceBelow = viewportHeight - anchorRect.bottom - PANEL_GAP - VIEWPORT_GAP
  const spaceAbove = anchorRect.top - PANEL_GAP - VIEWPORT_GAP
  const anchorCenterX = anchorRect.left + anchorRect.width / 2
  const centeredLeft = anchorCenterX - panelRect.width / 2
  const left = clamp(centeredLeft, VIEWPORT_GAP, viewportWidth - VIEWPORT_GAP - panelRect.width)
  const isTop = resolvedPlacement.value.side === 'top'
  const maxHeight = Math.max(isTop ? spaceAbove : spaceBelow, 0)

  // 日期范围面板固定以触发器中心线对齐，并按上下方向切换动画偏移。
  panelStyle.value = {
    left: `${left}px`,
    top: isTop ? 'auto' : `${anchorRect.bottom + PANEL_GAP}px`,
    bottom: isTop ? `${viewportHeight - anchorRect.top + PANEL_GAP}px` : 'auto',
    maxHeight: `${maxHeight}px`,
    '--picker-base-transform': 'translate3d(0, 0, 0)',
    '--picker-enter-transform': isTop ? 'translate3d(0, 4px, 0)' : 'translate3d(0, -4px, 0)',
  } as CSSProperties
  panelReady.value = true
}

const handleViewportChange = (event?: Event) => {
  if (event?.target instanceof Node && (panelRef.value?.contains(event.target) || rootRef.value?.contains(event.target))) {
    return
  }

  if (open.value) {
    void syncPanelPosition()
  }
}

watch(open, (value) => {
  if (value) {
    void syncPanelPosition()
    return
  }

  panelReady.value = false
})

watch(
  () => resolvedPlacement.value.side,
  () => {
    if (open.value) {
      void syncPanelPosition()
    }
  },
)

onMounted(() => {
  window.addEventListener('resize', handleViewportChange)
  window.addEventListener('scroll', handleViewportChange, true)
})

onBeforeUnmount(() => {
  window.removeEventListener('resize', handleViewportChange)
  window.removeEventListener('scroll', handleViewportChange, true)
})
</script>

<template>
  <div
    ref="rootRef"
    class="base-date-range-picker"
    :class="{
      'is-disabled': props.disabled,
      'is-full-width': props.fullWidth,
      'is-invalid': props.invalid,
    }"
  >
    <button
      class="base-date-range-picker__trigger"
      :class="{ 'is-open': open, 'is-placeholder': !modelValue?.[0] }"
      :disabled="props.disabled"
      type="button"
      @click.stop="handleTogglePanel"
      @keydown="handleTriggerKeydown"
    >
      <BaseIcon class="base-date-range-picker__trigger-icon" name="calendar-range" :size="16" />
      <span class="base-date-range-picker__value">{{ selectedLabel || displayPlaceholder }}</span>
      <BaseIcon class="base-date-range-picker__chevron" name="chevron-down" :size="16" />
    </button>

    <transition name="picker-fade">
      <div
        v-if="open"
        ref="panelRef"
        class="base-date-range-picker__panel"
        :class="{ 'is-top': resolvedPlacement.side === 'top', 'is-ready': panelReady }"
        :style="panelStyle"
        @click.stop
      >
        <AppScrollbar axis="y" class="base-date-range-picker__scrollbar">
          <div class="base-date-range-picker__panel-inner">
            <div class="base-date-range-picker__toolbar">
              <div class="base-date-range-picker__toolbar-copy">
                <strong>{{ t('dateRangePicker.toolbarTitle') }}</strong>
                <span>{{ selectedLabel || displayPlaceholder }}</span>
              </div>
              <div class="base-date-range-picker__toolbar-actions">
                <BaseButton size="sm" type="text" @click="setToday">{{ t('common.today') }}</BaseButton>
                <BaseButton size="sm" type="text" @click="setRelativeRange(7)">{{ t('common.last7Days') }}</BaseButton>
                <BaseButton size="sm" type="text" @click="setRelativeRange(30)">{{ t('common.last30Days') }}</BaseButton>
              </div>
            </div>

            <div class="base-date-range-picker__months">
              <section v-for="(month, index) in panelMonths" :key="month.key" class="base-date-range-picker__month">
                <header class="base-date-range-picker__month-header">
                  <div class="base-date-range-picker__month-nav-group base-date-range-picker__month-nav-group--start">
                    <template v-if="index === 0">
                      <button
                        class="base-date-range-picker__month-nav"
                        type="button"
                        :title="t('dateRangePicker.previousYear')"
                        @click.stop="anchorMonth = addCalendarMonths(anchorMonth, -12)"
                      >
                        <span class="base-date-range-picker__month-nav-double">
                          <BaseIcon name="chevron-left" :size="14" />
                          <BaseIcon name="chevron-left" :size="14" />
                        </span>
                      </button>
                      <button
                        class="base-date-range-picker__month-nav"
                        type="button"
                        :title="t('dateRangePicker.previousMonth')"
                        @click.stop="anchorMonth = addCalendarMonths(anchorMonth, -1)"
                      >
                        <BaseIcon name="chevron-left" :size="16" />
                      </button>
                    </template>
                  </div>

                  <strong class="base-date-range-picker__month-title">{{ month.label }}</strong>

                  <div class="base-date-range-picker__month-nav-group base-date-range-picker__month-nav-group--end">
                    <template v-if="index === panelMonths.length - 1">
                      <button
                        class="base-date-range-picker__month-nav"
                        type="button"
                        :title="t('dateRangePicker.nextMonth')"
                        @click.stop="anchorMonth = addCalendarMonths(anchorMonth, 1)"
                      >
                        <BaseIcon name="chevron-right" :size="16" />
                      </button>
                      <button
                        class="base-date-range-picker__month-nav"
                        type="button"
                        :title="t('dateRangePicker.nextYear')"
                        @click.stop="anchorMonth = addCalendarMonths(anchorMonth, 12)"
                      >
                        <span class="base-date-range-picker__month-nav-double">
                          <BaseIcon name="chevron-right" :size="14" />
                          <BaseIcon name="chevron-right" :size="14" />
                        </span>
                      </button>
                    </template>
                  </div>
                </header>

                <div class="base-date-range-picker__weekdays">
                  <span v-for="weekday in weekdayLabels" :key="weekday" class="base-date-range-picker__weekday">
                    {{ weekday }}
                  </span>
                </div>

                <div class="base-date-range-picker__grid">
                  <button
                    v-for="cell in month.cells"
                    :key="cell.dateString"
                    class="base-date-range-picker__day"
                    :class="{
                      'is-outside': !cell.inCurrentMonth,
                      'is-selected': isSelected(cell.dateString),
                      'is-in-range': isInRange(cell.dateString),
                      'is-disabled': cell.disabled,
                    }"
                    :disabled="cell.disabled"
                    type="button"
                    @mouseenter="hoverDate = cell.dateString"
                    @click="selectDate(cell.dateString)"
                  >
                    {{ cell.day }}
                  </button>
                </div>
              </section>
            </div>

            <footer class="base-date-range-picker__footer">
              <BaseButton size="sm" type="text" @click="clearSelection">{{ t('dateRangePicker.clear') }}</BaseButton>
              <BaseButton size="sm" type="primary" :disabled="!draftStart || !draftEnd" @click="applySelection">
                {{ t('dateRangePicker.apply') }}
              </BaseButton>
            </footer>
          </div>
        </AppScrollbar>
      </div>
    </transition>
  </div>
</template>

<style scoped>
.base-date-range-picker {
  position: relative;
  display: inline-flex;
  flex-direction: column;
  gap: 6px;
  max-width: 100%;
}

.base-date-range-picker.is-full-width {
  width: 100%;
}

.base-date-range-picker__trigger {
  min-height: 42px;
  padding: 0 12px 0 14px;
  border: 1px solid var(--color-border);
  border-radius: var(--radius-sm);
  background:
    linear-gradient(180deg, var(--color-surface-strong) 0%, var(--color-surface) 100%);
  color: var(--color-text);
  display: inline-flex;
  align-items: center;
  gap: 10px;
  cursor: pointer;
  box-shadow: var(--shadow-xs);
  transition:
    border-color var(--transition-base),
    box-shadow var(--transition-base),
    background-color var(--transition-base);
}

.base-date-range-picker.is-full-width .base-date-range-picker__trigger {
  width: 100%;
}

.base-date-range-picker__trigger:hover {
  border-color: var(--color-border-strong);
  background:
    linear-gradient(180deg, var(--color-surface) 0%, var(--color-surface-soft) 100%);
}

.base-date-range-picker__trigger:focus-visible,
.base-date-range-picker__trigger.is-open {
  outline: none;
  border-color: var(--color-border-strong);
  box-shadow: 0 0 0 4px var(--color-focus-ring);
}

.base-date-range-picker.is-invalid .base-date-range-picker__trigger {
  border-color: color-mix(in srgb, var(--color-danger) 72%, var(--color-surface) 28%);
  box-shadow: 0 0 0 4px color-mix(in srgb, var(--color-danger) 18%, transparent);
}

.base-date-range-picker.is-invalid .base-date-range-picker__trigger:focus-visible,
.base-date-range-picker.is-invalid .base-date-range-picker__trigger.is-open {
  border-color: var(--color-danger);
  box-shadow: 0 0 0 4px var(--color-danger-ring);
}

.base-date-range-picker.is-disabled .base-date-range-picker__trigger {
  opacity: 0.56;
  cursor: not-allowed;
}

.base-date-range-picker__trigger.is-placeholder .base-date-range-picker__value {
  color: var(--color-text-muted);
}

.base-date-range-picker__trigger-icon {
  color: var(--color-text-muted);
  flex: none;
}

.base-date-range-picker__value {
  min-width: 0;
  flex: 1;
  text-align: left;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  font-size: var(--font-size-md);
  font-weight: var(--font-weight-semibold);
  letter-spacing: -0.01em;
}

.base-date-range-picker__chevron {
  color: var(--color-text-muted);
  transition: transform var(--transition-base);
}

.base-date-range-picker__trigger.is-open .base-date-range-picker__chevron {
  transform: rotate(180deg);
}

.base-date-range-picker__panel {
  position: fixed;
  width: min(640px, calc(100vw - 32px));
  padding: 0;
  border: 1px solid var(--color-border);
  border-radius: 20px;
  background:
    linear-gradient(180deg, var(--color-surface-elevated) 0%, var(--color-surface-soft) 100%);
  box-shadow: var(--shadow-panel);
  overflow: hidden;
  z-index: 50;
  backdrop-filter: blur(18px);
  visibility: hidden;
  pointer-events: none;
  transform: var(--picker-base-transform);
}

.base-date-range-picker__panel.is-ready {
  visibility: visible;
  pointer-events: auto;
}

.base-date-range-picker__scrollbar {
  max-height: inherit;
  min-height: 0;
}

.base-date-range-picker__panel-inner {
  padding: 16px;
}

.base-date-range-picker__panel.is-top {
  transform-origin: center bottom;
}

.base-date-range-picker__panel:not(.is-top) {
  transform-origin: center top;
}

.base-date-range-picker__toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  margin-bottom: 14px;
  padding-bottom: 14px;
  border-bottom: 1px solid var(--color-border-soft);
}

.base-date-range-picker__toolbar-copy {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.base-date-range-picker__toolbar-copy strong {
  font-size: var(--font-size-md);
  letter-spacing: -0.02em;
}

.base-date-range-picker__toolbar-copy span {
  color: var(--color-text-muted);
  font-size: var(--font-size-xs);
}

.base-date-range-picker__toolbar-actions {
  display: inline-flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
}

.base-date-range-picker__months {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 12px;
}

.base-date-range-picker__footer {
  margin-top: 14px;
  padding-top: 14px;
  border-top: 1px solid var(--color-border-soft);
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
}

.base-date-range-picker__month {
  padding: 12px;
  border: 1px solid var(--color-border-soft);
  border-radius: 16px;
  background:
    linear-gradient(180deg, var(--color-surface) 0%, color-mix(in srgb, var(--color-surface) 90%, var(--color-fill-soft) 10%) 100%);
}

.base-date-range-picker__month-header {
  display: grid;
  grid-template-columns: 72px 1fr 72px;
  align-items: center;
  margin-bottom: 10px;
  gap: 8px;
}

.base-date-range-picker__month-title {
  text-align: center;
  font-size: var(--font-size-md);
  font-weight: var(--font-weight-semibold);
  letter-spacing: -0.02em;
}

.base-date-range-picker__month-nav-group {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  min-width: 0;
}

.base-date-range-picker__month-nav-group--start {
  justify-content: flex-start;
}

.base-date-range-picker__month-nav-group--end {
  justify-content: flex-end;
}

.base-date-range-picker__month-nav {
  border: 1px solid var(--color-border);
  border-radius: 10px;
  background: var(--color-surface);
  color: var(--color-text);
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex: none;
  cursor: pointer;
  transition:
    border-color var(--transition-base),
    background-color var(--transition-base),
    box-shadow var(--transition-base);
}

.base-date-range-picker__month-nav-double {
  display: inline-flex;
  align-items: center;
  gap: 0;
  flex: none;
  white-space: nowrap;
}

.base-date-range-picker__month-nav-double :deep(.base-icon:first-child) {
  margin-right: -8px;
}

.base-date-range-picker__month-nav:hover {
  border-color: var(--color-border-strong);
  background: var(--color-surface-soft);
}

.base-date-range-picker__month-nav:focus-visible {
  outline: none;
  box-shadow: 0 0 0 4px var(--color-focus-ring);
}

.base-date-range-picker__weekdays,
.base-date-range-picker__grid {
  display: grid;
  grid-template-columns: repeat(7, minmax(0, 1fr));
  gap: 4px;
}

.base-date-range-picker__weekdays {
  margin-bottom: 6px;
}

.base-date-range-picker__weekday {
  height: 28px;
  color: var(--color-text-muted);
  font-size: 11px;
  text-transform: uppercase;
  letter-spacing: 0.04em;
  display: inline-flex;
  align-items: center;
  justify-content: center;
}

.base-date-range-picker__day {
  height: 36px;
  border: none;
  border-radius: 12px;
  background: transparent;
  color: var(--color-text);
  font-size: 13px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
  transition:
    background-color var(--transition-base),
    color var(--transition-base),
    box-shadow var(--transition-base);
}

.base-date-range-picker__day:hover {
  background: var(--color-fill-soft);
}

.base-date-range-picker__day:focus-visible {
  outline: none;
  box-shadow: inset 0 0 0 1px var(--color-border-strong), 0 0 0 4px var(--color-focus-ring);
}

.base-date-range-picker__day.is-outside {
  color: var(--color-text-subtle);
}

.base-date-range-picker__day.is-in-range {
  background: color-mix(in srgb, var(--color-fill-inverse) 8%, transparent);
}

.base-date-range-picker__day.is-selected {
  background: var(--color-fill-inverse);
  color: var(--color-text-inverse);
  font-weight: var(--font-weight-semibold);
  box-shadow: var(--shadow-soft);
}

.base-date-range-picker__day.is-disabled {
  opacity: 0.32;
  cursor: not-allowed;
}

.base-date-range-picker__day.is-disabled:hover {
  background: transparent;
}

.picker-fade-enter-active,
.picker-fade-leave-active {
  transition: opacity var(--transition-base), transform var(--transition-base);
}

.picker-fade-enter-from,
.picker-fade-leave-to {
  opacity: 0;
  transform: var(--picker-enter-transform);
}

@media (max-width: 900px) {
  .base-date-range-picker {
    width: 100%;
  }

  .base-date-range-picker__trigger {
    width: 100%;
  }

  .base-date-range-picker__panel {
    width: min(640px, calc(100vw - 24px));
  }

  .base-date-range-picker__panel-inner {
    padding: 14px;
  }

  .base-date-range-picker__toolbar {
    align-items: flex-start;
    flex-direction: column;
  }

  .base-date-range-picker__toolbar-actions {
    width: 100%;
    flex-wrap: nowrap;
    overflow-x: auto;
    scrollbar-width: none;
    -ms-overflow-style: none;
  }

  .base-date-range-picker__toolbar-actions::-webkit-scrollbar {
    display: none;
  }

  .base-date-range-picker__toolbar-actions :deep(.base-button) {
    flex: none;
    white-space: nowrap;
  }

  .base-date-range-picker__months {
    grid-template-columns: 1fr;
  }

  .base-date-range-picker__footer {
    align-items: stretch;
    flex-direction: column;
  }

  .base-date-range-picker__footer :deep(.base-button) {
    width: 100%;
  }
}
</style>
