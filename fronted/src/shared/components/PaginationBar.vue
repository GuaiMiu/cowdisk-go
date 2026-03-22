<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'

import BaseButton from '@/shared/components/base/BaseButton.vue'
import BaseIcon from '@/shared/components/base/BaseIcon.vue'
import BaseSelect from '@/shared/components/base/BaseSelect.vue'

const props = withDefaults(
  defineProps<{
    page: number
    pageSize: number
    pageSizeOptions?: number[]
    total: number
  }>(),
  {
    pageSizeOptions: () => [10, 20, 50, 100],
  },
)

const emit = defineEmits<{
  (event: 'change', page: number): void
  (event: 'page-size-change', pageSize: number): void
}>()

const { t } = useI18n()
const containerRef = ref<HTMLElement | null>(null)
const pageInput = ref(String(props.page))
const containerWidth = ref(0)

const totalPages = computed(() => Math.max(1, Math.ceil(props.total / props.pageSize)))
const startIndex = computed(() => (props.total === 0 ? 0 : (props.page - 1) * props.pageSize + 1))
const endIndex = computed(() => Math.min(props.total, props.page * props.pageSize))

const pageSizeOptions = computed(() => {
  return props.pageSizeOptions.map((value) => ({
    label: t('pagination.pageSizeOption', { size: value }),
    value,
  }))
})

const pageItems = computed(() => {
  const total = totalPages.value
  const current = props.page

  if (total <= 7) {
    return Array.from({ length: total }, (_, index) => index + 1)
  }

  const items: Array<number | string> = [1]
  const start = Math.max(2, current - 1)
  const end = Math.min(total - 1, current + 1)

  if (start > 2) {
    items.push('start-ellipsis')
  }

  for (let page = start; page <= end; page += 1) {
    items.push(page)
  }

  if (end < total - 1) {
    items.push('end-ellipsis')
  }

  items.push(total)
  return items
})

const layoutMode = computed<'full' | 'compact' | 'minimal'>(() => {
  const width = containerWidth.value

  // 按容器真实宽度分三档，避免“空间还够却提前进入极简态”。
  if (width >= 900) {
    return 'full'
  }

  if (width >= 620) {
    return 'compact'
  }

  return 'minimal'
})

const showRangeSummary = computed(() => layoutMode.value === 'full')
const showPageSize = computed(() => layoutMode.value === 'full')
const showEdgeActions = computed(() => layoutMode.value === 'full')
const showPageItems = computed(() => layoutMode.value !== 'minimal')
const showCurrentText = computed(() => layoutMode.value === 'minimal')
const compactJumper = computed(() => layoutMode.value === 'minimal')
const iconNav = computed(() => layoutMode.value === 'minimal')

let resizeObserver: ResizeObserver | null = null

const syncContainerWidth = () => {
  containerWidth.value = containerRef.value?.clientWidth || 0
}

const emitPageChange = (page: number) => {
  const nextPage = Math.min(Math.max(1, page), totalPages.value)

  if (nextPage !== props.page) {
    emit('change', nextPage)
  }
}

const submitPageInput = () => {
  const nextPage = Number(pageInput.value)

  if (!Number.isFinite(nextPage)) {
    pageInput.value = String(props.page)
    return
  }

  emitPageChange(nextPage)
}

onMounted(() => {
  syncContainerWidth()
  resizeObserver = new ResizeObserver(() => {
    syncContainerWidth()
  })

  if (containerRef.value) {
    resizeObserver.observe(containerRef.value)
  }
})

onBeforeUnmount(() => {
  resizeObserver?.disconnect()
})

watch(
  () => props.page,
  (page) => {
    // 页码变化后同步输入框，避免跳页后仍显示旧值。
    pageInput.value = String(page)
  },
  { immediate: true },
)
</script>

<template>
  <footer ref="containerRef" class="pagination-bar" :class="`is-${layoutMode}`">
    <div class="pagination-bar__summary">
      <span v-if="showRangeSummary" class="pagination-bar__summary-range">
        {{ t('pagination.summaryRange', { start: startIndex, end: endIndex }) }}
      </span>
      <span class="pagination-bar__summary-total">
        {{ t('pagination.summaryTotal', { total: props.total }) }}
      </span>
      <div v-if="showPageSize" class="pagination-bar__page-size">
        <BaseSelect
          class="pagination-bar__page-size-select"
          :full-width="false"
          :model-value="props.pageSize"
          :options="pageSizeOptions"
          placement="top"
          @update:model-value="emit('page-size-change', Number($event))"
        />
      </div>
    </div>

    <div class="pagination-bar__controls">
      <div class="pagination-bar__actions">
        <BaseButton
          v-if="showEdgeActions"
          :disabled="props.page <= 1"
          size="sm"
          type="default"
          @click="emitPageChange(1)"
        >
          {{ t('pagination.first') }}
        </BaseButton>

        <BaseButton :disabled="props.page <= 1" size="sm" type="default" @click="emitPageChange(props.page - 1)">
          <BaseIcon v-if="iconNav" name="chevron-left" :size="16" />
          <template v-else>{{ t('pagination.prev') }}</template>
        </BaseButton>

        <div v-if="showPageItems" class="pagination-bar__pages">
          <template v-for="item in pageItems" :key="item">
            <span v-if="typeof item === 'string'" class="pagination-bar__ellipsis">...</span>
            <BaseButton
              v-else
              :type="item === props.page ? 'primary' : 'default'"
              size="sm"
              @click="emitPageChange(item)"
            >
              {{ item }}
            </BaseButton>
          </template>
        </div>

        <span v-if="showCurrentText" class="pagination-bar__current">
          {{ t('pagination.current', { page: props.page, total: totalPages }) }}
        </span>

        <BaseButton
          :disabled="props.page >= totalPages"
          size="sm"
          type="default"
          @click="emitPageChange(props.page + 1)"
        >
          <BaseIcon v-if="iconNav" name="chevron-right" :size="16" />
          <template v-else>{{ t('pagination.next') }}</template>
        </BaseButton>

        <BaseButton
          v-if="showEdgeActions"
          :disabled="props.page >= totalPages"
          size="sm"
          type="default"
          @click="emitPageChange(totalPages)"
        >
          {{ t('pagination.last') }}
        </BaseButton>
      </div>

      <div class="pagination-bar__jumper" :class="{ 'is-compact': compactJumper }">
        <span v-if="!compactJumper">{{ t('pagination.jumpTo') }}</span>
        <input
          v-model="pageInput"
          class="pagination-bar__jumper-input"
          inputmode="numeric"
          min="1"
          :max="totalPages"
          type="number"
          @keydown.enter.prevent="submitPageInput"
          @blur="submitPageInput"
        />
        <span v-if="!compactJumper">{{ t('pagination.page') }}</span>
      </div>
    </div>
  </footer>
</template>

<style scoped>
.pagination-bar {
  display: grid;
  grid-template-columns: auto minmax(0, 1fr);
  align-items: center;
  gap: 16px;
  padding-top: 6px;
  min-width: 0;
}

.pagination-bar__summary,
.pagination-bar__controls,
.pagination-bar__actions,
.pagination-bar__page-size,
.pagination-bar__pages,
.pagination-bar__jumper {
  display: flex;
  align-items: center;
  min-width: 0;
}

.pagination-bar__summary {
  gap: 12px;
  overflow: visible;
}

.pagination-bar__controls {
  width: 100%;
  justify-content: flex-end;
  gap: 12px;
  overflow: visible;
}

.pagination-bar__actions {
  gap: 8px;
  flex-wrap: nowrap;
  min-width: 0;
}

.pagination-bar__pages {
  gap: 8px;
  min-width: 0;
}

.pagination-bar span {
  color: var(--color-text-muted);
  font-size: 13px;
  white-space: nowrap;
}

.pagination-bar__summary-total,
.pagination-bar__current {
  font-weight: 600;
}

.pagination-bar__page-size {
  gap: 8px;
}

.pagination-bar__pages :deep(.base-button) {
  min-width: 36px;
  padding-inline: 0;
}

.pagination-bar__ellipsis {
  width: 24px;
  text-align: center;
}

.pagination-bar__jumper {
  gap: 8px;
  flex: none;
}

.pagination-bar__jumper.is-compact {
  gap: 6px;
}

.pagination-bar__jumper-input {
  width: 64px;
  min-height: 36px;
  padding: 0 10px;
  border: 1px solid var(--color-border);
  border-radius: 10px;
  background: var(--color-surface);
  color: var(--color-text);
  outline: none;
  transition: border-color var(--transition-base), box-shadow var(--transition-base);
}

.pagination-bar__jumper-input:focus {
  border-color: var(--color-border-strong);
  box-shadow: 0 0 0 4px var(--color-focus-ring);
}

.pagination-bar__jumper-input::-webkit-outer-spin-button,
.pagination-bar__jumper-input::-webkit-inner-spin-button {
  -webkit-appearance: none;
  margin: 0;
}

.pagination-bar__jumper-input[type='number'] {
  -moz-appearance: textfield;
}

.pagination-bar.is-minimal {
  gap: 12px;
}

.pagination-bar.is-minimal .pagination-bar__jumper-input {
  width: 52px;
  min-height: 32px;
  padding-inline: 8px;
}
</style>


