<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'

import BaseButton from '@/shared/components/base/BaseButton.vue'
import CheckboxIndicator from '@/shared/components/base/CheckboxIndicator.vue'
import BaseTreeCheck from '@/shared/components/base/BaseTreeCheck.vue'

import type { MenuItem } from '@/types/admin'

interface MenuTreeOption {
  children: MenuTreeOption[]
  label: string
  value: number
}

interface TreeCheckInstance {
  clearAll: () => void
  collapseAll: () => void
  expandAll: () => void
  selectAll: () => void
}

const modelValue = defineModel<number[]>({
  default: [],
})

const props = defineProps<{
  menus: MenuItem[]
}>()

const { t } = useI18n()
const treeCheckRef = ref<TreeCheckInstance | null>(null)
const allExpanded = ref(true)

const menuTreeOptions = computed(() => {
  const childrenMap = new Map<number, MenuItem[]>()

  props.menus.forEach((item) => {
    const siblings = childrenMap.get(item.parent_id) || []
    siblings.push(item)
    childrenMap.set(item.parent_id, siblings)
  })

  const buildTree = (parentID: number): MenuTreeOption[] => {
    return (childrenMap.get(parentID) || [])
      .sort((left, right) => left.sort - right.sort)
      .map((item) => ({
        label: item.name,
        value: item.id,
        children: buildTree(item.id),
      }))
  }

  // 菜单授权区按树结构渲染，避免表单层重复关心菜单层级转换。
  return buildTree(0)
})

const allMenuValues = computed(() => {
  const values: number[] = []

  const walk = (nodes: MenuTreeOption[]) => {
    nodes.forEach((node) => {
      values.push(node.value)
      walk(node.children)
    })
  }

  walk(menuTreeOptions.value)
  return values
})

const allSelected = computed(() => {
  if (allMenuValues.value.length === 0) {
    return false
  }

  return allMenuValues.value.every((value) => modelValue.value.includes(value))
})

const partiallySelected = computed(() => {
  if (allMenuValues.value.length === 0) {
    return false
  }

  const checkedCount = allMenuValues.value.filter((value) => modelValue.value.includes(value)).length
  return checkedCount > 0 && checkedCount < allMenuValues.value.length
})

const toggleSelectAllMenus = () => {
  if (allSelected.value || partiallySelected.value) {
    treeCheckRef.value?.clearAll()
  } else {
    treeCheckRef.value?.selectAll()
  }
}

const toggleExpandState = () => {
  if (allExpanded.value) {
    treeCheckRef.value?.collapseAll()
  } else {
    treeCheckRef.value?.expandAll()
  }
}

const syncExpandState = (value: boolean) => {
  allExpanded.value = value
}
</script>

<template>
  <section class="permission-panel">
    <div class="permission-panel__header">
      <div class="permission-panel__title">{{ t('roleManagement.form.fields.menuIds') }}</div>
      <div class="permission-panel__actions">
        <button class="permission-panel__toggle-all" type="button" @click="toggleSelectAllMenus">
          <CheckboxIndicator :checked="allSelected" :indeterminate="partiallySelected" />
          <span>{{ t('roleManagement.form.selectAll') }}</span>
        </button>
        <BaseButton size="sm" type="default" @click="toggleExpandState">
          {{ allExpanded ? t('common.collapseAll') : t('common.expandAll') }}
        </BaseButton>
      </div>
    </div>

    <BaseTreeCheck
      ref="treeCheckRef"
      v-model="modelValue"
      :options="menuTreeOptions"
      max-height="360px"
      @expand-change="syncExpandState"
    />
  </section>
</template>

<style scoped>
.permission-panel {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.permission-panel__header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
}

.permission-panel__title {
  font-size: var(--font-size-sm);
  font-weight: var(--font-weight-semibold);
  letter-spacing: 0.01em;
  color: var(--color-text-muted);
}

.permission-panel__actions {
  display: flex;
  align-items: center;
  gap: 12px;
}

.permission-panel__toggle-all {
  padding: 0;
  border: none;
  background: transparent;
  display: inline-flex;
  align-items: center;
  gap: 8px;
  color: var(--color-text);
  font-size: 14px;
  font-weight: 600;
  cursor: pointer;
}

@media (max-width: 768px) {
  .permission-panel__header {
    flex-direction: column;
    align-items: stretch;
  }

  .permission-panel__actions {
    justify-content: space-between;
  }
}
</style>


