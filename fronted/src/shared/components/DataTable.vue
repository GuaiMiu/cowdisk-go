<script setup lang="ts">
import { computed, ref, watch } from 'vue'

import AppScrollbar from '@/shared/components/AppScrollbar.vue'
import BaseCheckbox from '@/shared/components/base/BaseCheckbox.vue'

import { buildGridTemplateColumns, resolveDefaultSortState, resolveFixedColumns, sortRows } from '@/utils/table'

import type { DataTableColumn, RowKey, SortState } from '@/types/table'
import type { ResolvedColumn } from '@/utils/table'

const props = defineProps<{
  columns: DataTableColumn[]
  emptyText?: string
  fill?: boolean
  loading?: boolean
  rowKey?: ((row: unknown) => number | string) | string
  selectable?: boolean
  selectedRowKeys?: RowKey[]
  rows: unknown[]
}>()

const emit = defineEmits<{
  (event: 'sort-change', payload: SortState | null): void
  (event: 'selection-change', payload: RowKey[]): void
  (event: 'update:selectedRowKeys', payload: RowKey[]): void
}>()

const sortState = ref<SortState | null>(resolveDefaultSortState(props.columns))
const headerViewportRef = ref<HTMLDivElement | null>(null)

const resolvedColumns = computed<ResolvedColumn[]>(() => resolveFixedColumns(props.columns))
const sortedRows = computed(() => sortRows(props.rows, props.columns, sortState.value))
const normalizedSelectedKeys = computed<RowKey[]>(() => props.selectedRowKeys || [])
const normalizedRowsWithKey = computed(() => {
  return sortedRows.value.map((row, index) => ({
    key: getRowKey(row, index),
    row,
  }))
})
const selectableRows = computed(() => normalizedRowsWithKey.value)
const selectedKeySet = computed(() => new Set(normalizedSelectedKeys.value))
const allSelected = computed(() => {
  return selectableRows.value.length > 0 && selectableRows.value.every((item) => selectedKeySet.value.has(item.key))
})
const partiallySelected = computed(() => {
  return !allSelected.value && selectableRows.value.some((item) => selectedKeySet.value.has(item.key))
})
const selectionColumn = computed<ResolvedColumn[]>(() => {
  if (!props.selectable) {
    return []
  }

  return [
    {
      key: '__selection__',
      label: '',
      width: 52,
      align: 'center',
      fixed: 'left',
      left: 0,
    },
  ]
})
const tableColumns = computed<ResolvedColumn[]>(() => {
  return [...selectionColumn.value, ...resolvedColumns.value].map((column, index, columns) => {
    if (!props.selectable) {
      return column
    }

    if (index === 0) {
      return column
    }

    const selectionWidth = 52
    if (column.fixed === 'left') {
      return {
        ...column,
        left: (column.left || 0) + selectionWidth,
      }
    }

    return column
  })
})
const gridTemplateColumns = computed(() => buildGridTemplateColumns(tableColumns.value))

watch(
  () => props.columns,
  (columns) => {
    const defaultState = resolveDefaultSortState(columns)
    if (!sortState.value || !columns.some((column) => column.key === sortState.value?.key)) {
      sortState.value = defaultState
    }
  },
  { deep: true },
)

watch(
  normalizedRowsWithKey,
  (items) => {
    if (!props.selectable) {
      return
    }

    const visibleKeys = new Set(items.map((item) => item.key))
    const nextKeys = normalizedSelectedKeys.value.filter((key) => visibleKeys.has(key))

    if (nextKeys.length !== normalizedSelectedKeys.value.length) {
      // 数据源切换后同步清理不可见行选中状态，避免分页/筛选残留脏选择。
      emitSelection(nextKeys)
    }
  },
  { deep: true },
)

const getRowKey = (row: unknown, index: number) => {
  if (typeof props.rowKey === 'function') {
    return props.rowKey(row)
  }

  if (typeof props.rowKey === 'string') {
    return ((row as Record<string, unknown>)[props.rowKey] as string | number) ?? index
  }

  return index
}

function emitSelection(keys: RowKey[]) {
  emit('update:selectedRowKeys', keys)
  emit('selection-change', keys)
}

const toggleRowSelection = (rowKey: RowKey, checked: boolean) => {
  const nextKeys = new Set(normalizedSelectedKeys.value)

  if (checked) {
    nextKeys.add(rowKey)
  } else {
    nextKeys.delete(rowKey)
  }

  emitSelection(Array.from(nextKeys))
}

const toggleSelectAll = (checked: boolean) => {
  // 全选仅作用于当前表格可见行，方便和分页、树表格共存。
  emitSelection(checked ? selectableRows.value.map((item) => item.key) : [])
}

const toggleSort = (column: DataTableColumn) => {
  if (!column.sorter) {
    return
  }

  if (sortState.value?.key !== column.key) {
    sortState.value = { key: column.key, order: column.defaultSortOrder || 'asc' }
  } else if (sortState.value.order === 'asc') {
    sortState.value = { key: column.key, order: 'desc' }
  } else {
    sortState.value = null
  }

  emit('sort-change', sortState.value)
}

const getStickyClass = (column: ResolvedColumn) => {
  return {
    'is-fixed-left': column.fixed === 'left',
    'is-fixed-right': column.fixed === 'right',
    'is-selection': column.key === '__selection__',
  }
}

const getCellStyle = (column: ResolvedColumn) => {
  const align = column.align || 'left'
  return {
    justifyContent: align === 'right' ? 'flex-end' : align === 'center' ? 'center' : 'flex-start',
    left: column.fixed === 'left' && column.left !== undefined ? `${column.left}px` : undefined,
    right: column.fixed === 'right' && column.right !== undefined ? `${column.right}px` : undefined,
    textAlign: align,
  }
}

const getSortOrder = (column: DataTableColumn) => {
  return sortState.value?.key === column.key ? sortState.value.order : null
}

const syncHorizontalScroll = ({ scrollLeft }: { scrollLeft: number }) => {
  if (headerViewportRef.value) {
    headerViewportRef.value.scrollLeft = scrollLeft
  }
}
</script>

<template>
  <div class="data-table" :class="{ 'is-fill': props.fill }">
    <div ref="headerViewportRef" class="data-table__header-viewport">
      <div class="data-table__inner">
        <div class="data-table__head" :style="{ gridTemplateColumns }">
          <div
            v-for="column in tableColumns"
            :key="column.key"
            class="data-table__th"
            :class="getStickyClass(column)"
            :style="getCellStyle(column)"
          >
            <BaseCheckbox
              v-if="column.key === '__selection__'"
              :indeterminate="partiallySelected"
              :model-value="allSelected"
              @update:model-value="toggleSelectAll"
            />
            <button
              v-else-if="column.sorter"
              class="data-table__sorter"
              type="button"
              @click="toggleSort(column)"
            >
              <span>{{ column.label }}</span>
              <span class="data-table__sort-icons" :class="`is-${getSortOrder(column) || 'none'}`">
                <i class="is-up" />
                <i class="is-down" />
              </span>
            </button>
            <span v-else>{{ column.label }}</span>
          </div>
        </div>
      </div>
    </div>

    <AppScrollbar
      axis="both"
      class="data-table__scrollbar"
      :class="{ 'is-fill': props.fill }"
      @scroll="syncHorizontalScroll"
    >
      <div class="data-table__inner">
        <!-- 表头与滚动体拆开后，滚动区域只承载数据行，不再混入额外兼容偏移。 -->
        <div v-if="sortedRows.length > 0" class="data-table__body">
          <div
            v-for="({ row, key }) in normalizedRowsWithKey"
            :key="key"
            class="data-table__row"
            :style="{ gridTemplateColumns }"
          >
            <div
              v-for="column in tableColumns"
              :key="column.key"
              class="data-table__td"
              :class="getStickyClass(column)"
              :style="getCellStyle(column)"
            >
              <BaseCheckbox
                v-if="column.key === '__selection__'"
                :model-value="selectedKeySet.has(key)"
                @update:model-value="toggleRowSelection(key, $event)"
              />
              <slot :name="column.key" :row="row">
                {{ (row as Record<string, unknown>)[column.key] }}
              </slot>
            </div>
          </div>
        </div>

        <div v-else class="data-table__empty">
          {{ props.emptyText || '暂无数据' }}
        </div>
      </div>
    </AppScrollbar>

    <div v-if="props.loading" class="data-table__overlay" aria-live="polite">
      <span class="data-table__spinner" />
    </div>
  </div>
</template>

<style scoped>
.data-table {
  position: relative;
  display: flex;
  flex-direction: column;
  min-height: 0;
  overflow: hidden;
  border: 1px solid var(--color-border);
  border-radius: var(--radius-lg);
  background: var(--color-surface);
}

.data-table.is-fill {
  flex: 1;
}

.data-table__scrollbar {
  max-height: 70vh;
  min-height: 0;
  border-top: 1px solid var(--color-border);
}

.data-table__scrollbar.is-fill {
  height: 100%;
  max-height: none;
}

.data-table__body,
.data-table__empty {
  min-height: 100%;
}

.data-table__header-viewport {
  overflow: hidden;
  scrollbar-width: none;
}

.data-table__inner {
  min-width: fit-content;
}

.data-table__head,
.data-table__row {
  display: grid;
  align-items: stretch;
}

.data-table__th,
.data-table__td {
  padding: var(--space-4) var(--space-5);
  min-width: 0;
  vertical-align: top;
}

.data-table__head {
  background: var(--color-surface-soft);
}

.data-table__th {
  color: var(--color-text-muted);
  font-size: var(--font-size-sm);
  font-weight: var(--font-weight-semibold);
  letter-spacing: 0.01em;
  display: flex;
  align-items: center;
}

.data-table__row {
  border-bottom: 1px solid var(--color-border);
}

.data-table__row:last-child {
  border-bottom: none;
}

.data-table__td {
  font-size: var(--font-size-md);
  display: flex;
  align-items: flex-start;
  background: var(--color-surface);
}

.data-table__th.is-selection,
.data-table__td.is-selection {
  justify-content: center !important;
  align-items: center !important;
}

.data-table__th.is-fixed-left,
.data-table__td.is-fixed-left,
.data-table__th.is-fixed-right,
.data-table__td.is-fixed-right {
  position: sticky;
  z-index: 3;
}

.data-table__th.is-fixed-left,
.data-table__th.is-fixed-right {
  z-index: 6;
  background: var(--color-surface-soft);
}

.data-table__td.is-fixed-left,
.data-table__th.is-fixed-left {
  box-shadow: 1px 0 0 var(--color-border-soft);
}

.data-table__td.is-fixed-right,
.data-table__th.is-fixed-right {
  box-shadow: -1px 0 0 var(--color-border-soft);
}

.data-table__sorter {
  width: 100%;
  padding: 0;
  border: none;
  background: transparent;
  color: inherit;
  font: inherit;
  display: inline-flex;
  align-items: center;
  justify-content: inherit;
  gap: 8px;
  cursor: pointer;
}

.data-table__sort-icons {
  display: inline-flex;
  flex-direction: column;
  gap: 2px;
}

.data-table__sort-icons i {
  width: 0;
  height: 0;
  border-left: 4px solid transparent;
  border-right: 4px solid transparent;
  opacity: 0.28;
}

.data-table__sort-icons .is-up {
  border-bottom: 5px solid currentColor;
}

.data-table__sort-icons .is-down {
  border-top: 5px solid currentColor;
}

.data-table__sort-icons.is-asc .is-up,
.data-table__sort-icons.is-desc .is-down {
  opacity: 1;
}

.data-table__empty {
  min-height: 180px;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: var(--space-8) var(--space-5);
  color: var(--color-text-muted);
}

.data-table__overlay {
  position: absolute;
  inset: 57px 0 0;
  display: flex;
  align-items: center;
  justify-content: center;
  background: var(--color-card-muted-gradient-start);
  z-index: 8;
  pointer-events: none;
}

.data-table__spinner {
  width: 26px;
  height: 26px;
  border: 2px solid var(--color-border-strong);
  border-top-color: var(--color-text);
  border-radius: 50%;
  animation: data-table-spin 0.72s linear infinite;
}

@keyframes data-table-spin {
  to {
    transform: rotate(360deg);
  }
}
</style>


