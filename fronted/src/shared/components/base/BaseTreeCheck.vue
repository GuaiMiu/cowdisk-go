<script setup lang="ts">
import { computed, ref, watch } from 'vue'

import AppScrollbar from '@/shared/components/AppScrollbar.vue'
import CheckboxIndicator from '@/shared/components/base/CheckboxIndicator.vue'
import BaseIcon from '@/shared/components/base/BaseIcon.vue'

export interface TreeCheckOption {
  children?: TreeCheckOption[]
  description?: string
  label: string
  value: number
}

const modelValue = defineModel<number[]>({
  default: [],
})

const emit = defineEmits<{
  (event: 'expand-change', value: boolean): void
}>()

const props = withDefaults(
  defineProps<{
    maxHeight?: string
    options: TreeCheckOption[]
  }>(),
  {
    maxHeight: '320px',
  },
)

const expandedKeys = ref<number[]>([])

const collectParentValues = (nodes: TreeCheckOption[]): number[] => {
  return nodes.flatMap((node) => {
    const children = node.children || []
    if (children.length === 0) {
      return []
    }

    // 只收有子节点的值，供全部展开/收起复用。
    return [node.value, ...collectParentValues(children)]
  })
}

const treeMeta = computed(() => {
  const descendantsMap = new Map<number, number[]>()
  const allValues: number[] = []

  const walk = (nodes: TreeCheckOption[]): number[] => {
    return nodes.flatMap((node) => {
      allValues.push(node.value)
      const descendants = walk(node.children || [])
      descendantsMap.set(node.value, descendants)
      return [node.value, ...descendants]
    })
  }

  walk(props.options)
  return { allValues, descendantsMap }
})

const allParentValues = computed(() => collectParentValues(props.options))

const getDescendantValues = (value: number) => {
  return treeMeta.value.descendantsMap.get(value) || []
}

const treeOptions = computed(() => {
  const walk = (nodes: TreeCheckOption[], level: number): Array<TreeCheckOption & { level: number }> => {
    return nodes.flatMap((node) => {
      const hasChildren = (node.children || []).length > 0
      const nextRows: Array<TreeCheckOption & { level: number }> = [{ ...node, level }]

      if (hasChildren && expandedKeys.value.includes(node.value)) {
        nextRows.push(...walk(node.children || [], level + 1))
      }

      return nextRows
    })
  }

  return walk(props.options, 0)
})

const isAllExpanded = computed(() => {
  if (allParentValues.value.length === 0) {
    return false
  }

  return allParentValues.value.every((value) => expandedKeys.value.includes(value))
})

const isChecked = (node: TreeCheckOption) => {
  const selectedValues = new Set(modelValue.value)
  const subtreeValues = [node.value, ...getDescendantValues(node.value)]
  return subtreeValues.every((value) => selectedValues.has(value))
}

const isIndeterminate = (node: TreeCheckOption) => {
  const subtreeValues = [node.value, ...getDescendantValues(node.value)]
  if (subtreeValues.length <= 1) {
    return false
  }

  const selectedValues = new Set(modelValue.value)
  const checkedCount = subtreeValues.filter((value) => selectedValues.has(value)).length

  return checkedCount > 0 && checkedCount < subtreeValues.length
}

const toggleExpand = (value: number) => {
  const next = new Set(expandedKeys.value)
  if (next.has(value)) {
    next.delete(value)
  } else {
    next.add(value)
  }
  expandedKeys.value = Array.from(next)
}

const toggleCheck = (node: TreeCheckOption) => {
  const next = new Set(modelValue.value)
  const relationValues = [node.value, ...getDescendantValues(node.value)]
  const hasAnyChecked = relationValues.some((value) => next.has(value))
  const allChecked = relationValues.every((value) => next.has(value))

  relationValues.forEach((value) => {
    // 对任意父节点都按整棵子树联动，避免按钮权限在局部操作里遗漏。
    if (allChecked || hasAnyChecked) {
      next.delete(value)
    } else {
      next.add(value)
    }
  })

  modelValue.value = Array.from(next)
}

const expandAll = () => {
  expandedKeys.value = allParentValues.value
}

const collapseAll = () => {
  expandedKeys.value = []
}

const selectAll = () => {
  // 全选直接覆盖整棵树节点，避免局部状态残留。
  modelValue.value = [...treeMeta.value.allValues]
}

const clearAll = () => {
  // 取消全选时直接清空勾选，避免遗留半选状态。
  modelValue.value = []
}

watch(
  () => props.options,
  () => {
    // 树数据变化后默认展开父节点，避免每次打开弹窗都需要重新点开。
    expandAll()
  },
  { immediate: true, deep: true },
)

defineExpose({
  clearAll,
  collapseAll,
  expandAll,
  selectAll,
})

watch(
  isAllExpanded,
  (value) => {
    // 展开状态直接跟随当前展开键计算，保证按钮文案实时切换。
    emit('expand-change', value)
  },
  { immediate: true },
)
</script>

<template>
  <div class="tree-check">
    <AppScrollbar axis="y" class="tree-check__scrollbar" :style="{ maxHeight: props.maxHeight }">
      <div class="tree-check__list">
        <div
          v-for="node in treeOptions"
          :key="node.value"
          class="tree-check__item"
          :class="{ 'is-checked': isChecked(node), 'is-indeterminate': isIndeterminate(node) }"
          :style="{ paddingLeft: `${14 + node.level * 18}px` }"
        >
          <button
            v-if="(node.children || []).length > 0"
            class="tree-check__toggle"
            type="button"
            @click.stop="toggleExpand(node.value)"
          >
            <BaseIcon
              class="tree-check__toggle-icon"
              :class="{ 'is-expanded': expandedKeys.includes(node.value) }"
              name="chevron-down"
              :size="14"
            />
          </button>
          <span v-else class="tree-check__branch" />
          <!-- 选择按钮独立承载整块勾选交互，避免外层容器和内部按钮互相抢事件。 -->
          <button
            class="tree-check__selector"
            type="button"
            :aria-checked="isIndeterminate(node) ? 'mixed' : isChecked(node)"
            @click="toggleCheck(node)"
          >
            <span class="tree-check__checkbox">
              <CheckboxIndicator :checked="isChecked(node)" :indeterminate="isIndeterminate(node)" />
            </span>
            <span class="tree-check__content">
              <strong>{{ node.label }}</strong>
              <small v-if="node.description">{{ node.description }}</small>
            </span>
          </button>
        </div>
      </div>
    </AppScrollbar>
  </div>
</template>

<style scoped>
.tree-check {
  border: 1px solid var(--color-border);
  border-radius: 18px;
  background: linear-gradient(180deg, var(--color-card-gradient-start), var(--color-card-gradient-end));
  box-shadow: var(--shadow-pressed);
}

.tree-check__scrollbar {
  min-height: 180px;
}

.tree-check__list {
  display: flex;
  flex-direction: column;
  padding: 10px;
  gap: 4px;
}

.tree-check__item {
  min-height: 42px;
  padding: 10px 12px 10px 14px;
  border: 1px solid transparent;
  border-radius: 12px;
  display: flex;
  align-items: center;
  gap: 9px;
  transition:
    background-color var(--transition-base),
    border-color var(--transition-base),
    box-shadow var(--transition-base);
}

.tree-check__item:hover {
  background: var(--color-surface-overlay);
  border-color: var(--color-border-soft);
}

.tree-check__item.is-checked,
.tree-check__item.is-indeterminate {
  background: var(--color-surface-elevated);
  border-color: var(--color-border-strong);
  box-shadow: var(--shadow-soft);
}

.tree-check__toggle {
  width: 18px;
  height: 18px;
  padding: 0;
  border: none;
  background: transparent;
  color: var(--color-text-muted);
  cursor: pointer;
  flex: none;
}

.tree-check__toggle-icon {
  transition: transform var(--transition-base);
}

.tree-check__toggle-icon.is-expanded {
  transform: rotate(0deg);
}

.tree-check__toggle-icon:not(.is-expanded) {
  transform: rotate(-90deg);
}

.tree-check__branch {
  width: 18px;
  height: 18px;
  flex: none;
  position: relative;
  opacity: 0.7;
}

.tree-check__branch::before {
  content: '';
  position: absolute;
  left: 8px;
  top: 2px;
  bottom: 2px;
  width: 1px;
  background: color-mix(in srgb, var(--color-text-subtle) 36%, transparent);
}

.tree-check__checkbox {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 18px;
  height: 18px;
  flex: none;
  pointer-events: none;
}

.tree-check__selector {
  flex: 1;
  min-width: 0;
  padding: 0;
  border: none;
  background: transparent;
  display: flex;
  align-items: center;
  gap: 9px;
  text-align: left;
  cursor: pointer;
  transition:
    color var(--transition-base),
    filter var(--transition-base);
}

.tree-check__selector:hover,
.tree-check__selector:focus-visible {
  color: color-mix(in srgb, var(--color-text) 78%, transparent);
  filter: drop-shadow(0 0 4px var(--color-border-soft));
}

.tree-check__selector,
.tree-check__checkbox {
  color: var(--color-text-subtle);
}

.tree-check__item.is-checked .tree-check__selector,
.tree-check__item.is-indeterminate .tree-check__selector,
.tree-check__item.is-checked .tree-check__checkbox,
.tree-check__item.is-indeterminate .tree-check__checkbox {
  color: var(--color-text);
}

.tree-check__content {
  display: flex;
  flex-direction: column;
  justify-content: center;
  min-width: 0;
  flex: 1;
  pointer-events: none;
}

.tree-check__content strong {
  font-size: 14px;
  font-weight: 600;
  line-height: 1.4;
  color: var(--color-text);
}

.tree-check__checkbox :deep(svg) {
  pointer-events: none;
}
</style>


