<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

import { usePermission } from '@/app/composables/usePermission'
import DataTable from '@/shared/components/DataTable.vue'
import SearchInput from '@/shared/components/SearchInput.vue'
import SectionCard from '@/shared/components/SectionCard.vue'
import BaseButton from '@/shared/components/base/BaseButton.vue'
import BaseDateRangePicker from '@/shared/components/base/BaseDateRangePicker.vue'
import BaseIcon from '@/shared/components/base/BaseIcon.vue'
import BaseSelect from '@/shared/components/base/BaseSelect.vue'
import BaseSwitch from '@/shared/components/base/BaseSwitch.vue'

import MenuFormDialog from '../components/MenuFormDialog.vue'
import { useMenuManagement } from '../composables/useMenuManagement'

import type { MenuItem } from '@/types/admin'
import type { DataTableColumn } from '@/types/table'

const { t } = useI18n()
const { hasPerm } = usePermission()
const {
  allMenus,
  currentMenu,
  dialogVisible,
  expandedKeys,
  filters,
  loadMenus,
  loading,
  menuMap,
  openCreateDialog,
  openEditDialog,
  resetFilters,
  removeMenu,
  statusLoadingIDs,
  submitForm,
  submitting,
  toggleExpand,
  treeRows,
  updateStatus,
} = useMenuManagement()

const canCreateMenu = computed(() => hasPerm('system:menu:create'))
const canUpdateMenu = computed(() => hasPerm('system:menu:update'))
const canDeleteMenu = computed(() => hasPerm('system:menu:delete'))
const canManageMenus = computed(() => canUpdateMenu.value || canDeleteMenu.value)

const columns = computed<DataTableColumn[]>(() => [
  { key: 'name', label: t('menuManagement.table.columns.name'), minWidth: 260 },
  { key: 'type', label: t('menuManagement.table.columns.type'), width: 92, align: 'center' },
  { key: 'parent', label: t('menuManagement.table.columns.parent'), minWidth: 140 },
  { key: 'route_name', label: t('menuManagement.table.columns.routeName'), minWidth: 180 },
  { key: 'permission_char', label: t('menuManagement.table.columns.permissionChar'), minWidth: 180 },
  { key: 'status', label: t('menuManagement.table.columns.status'), width: 92, align: 'center' },
  ...(canManageMenus.value
    ? [{ key: 'actions', label: t('menuManagement.table.columns.actions'), minWidth: 180 } satisfies DataTableColumn]
    : []),
])

const statusOptions = computed(() => [
  { label: t('menuManagement.filters.allStatus'), value: '' },
  { label: t('menuManagement.status.enabled'), value: '1' },
  { label: t('menuManagement.status.disabled'), value: '0' },
])

const typeOptions = computed(() => [
  { label: t('menuManagement.filters.allTypes'), value: '' },
  { label: t('menuManagement.type.catalog'), value: '1' },
  { label: t('menuManagement.type.page'), value: '2' },
  { label: t('menuManagement.type.action'), value: '3' },
])

const formatMenuType = (value: number) => {
  if (value === 1) {
    return t('menuManagement.type.catalog')
  }

  if (value === 2) {
    return t('menuManagement.type.page')
  }

  return t('menuManagement.type.action')
}
</script>

<template>
  <div class="management-page">
    <SectionCard class="management-card">
      <div class="management-toolbar">
        <div class="management-toolbar__row management-toolbar__row--filters">
          <SearchInput
            v-model="filters.keyword"
            class="management-toolbar__search"
            :placeholder="t('menuManagement.filters.keywordPlaceholder')"
            @enter="loadMenus"
          />
          <BaseSelect v-model="filters.status" class="management-toolbar__select" :options="statusOptions" />
          <BaseSelect v-model="filters.type" class="management-toolbar__select" :options="typeOptions" />
          <BaseDateRangePicker v-model="filters.date_range" class="management-toolbar__date-range" />
          <div class="management-toolbar__spacer" />
          <BaseButton class="management-toolbar__query" type="default" @click="resetFilters">
            <BaseIcon name="reset" :size="15" />
            {{ t('common.reset') }}
          </BaseButton>
          <BaseButton class="management-toolbar__query" type="default" @click="loadMenus">
            <BaseIcon name="search" :size="15" />
            {{ t('common.query') }}
          </BaseButton>
        </div>
        <div class="management-toolbar__row management-toolbar__row--actions-compact">
          <div class="management-toolbar__spacer" />
          <BaseButton v-if="canCreateMenu" class="management-toolbar__primary" type="primary" @click="openCreateDialog">
            <BaseIcon name="plus" :size="15" />
            {{ t('common.createMenu') }}
          </BaseButton>
        </div>
      </div>
      <DataTable :columns="columns" fill :loading="loading" row-key="id" :rows="treeRows">
        <template #name="{ row }">
          <div class="tree-cell" :style="{ paddingLeft: `${(row as MenuItem & { level: number }).level * 20}px` }">
            <button
              v-if="(row as MenuItem & { hasChildren: boolean }).hasChildren"
              class="tree-cell__toggle"
              type="button"
              @click="toggleExpand((row as MenuItem).id)"
            >
              <BaseIcon
                class="tree-cell__toggle-icon"
                :class="{ 'is-expanded': expandedKeys.includes((row as MenuItem).id) }"
                name="chevron-down"
                :size="14"
              />
            </button>
            <span v-else class="tree-cell__branch" />
            <div class="cell-stack">
              <strong>{{ (row as MenuItem).name }}</strong>
              <span>{{ (row as MenuItem).description || t('menuManagement.table.noDescription') }}</span>
            </div>
          </div>
        </template>
        <template #type="{ row }">
          {{ formatMenuType((row as MenuItem).type) }}
        </template>
        <template #parent="{ row }">
          <span
            class="single-line-text"
            :title="(row as MenuItem).parent_id === 0 ? t('menuManagement.table.rootNode') : menuMap.get((row as MenuItem).parent_id) || t('menuManagement.table.parentFallback', { id: (row as MenuItem).parent_id })"
          >
            {{
              (row as MenuItem).parent_id === 0
                ? t('menuManagement.table.rootNode')
                : menuMap.get((row as MenuItem).parent_id) || t('menuManagement.table.parentFallback', { id: (row as MenuItem).parent_id })
            }}
          </span>
        </template>
        <template #route_name="{ row }">
          <span class="single-line-text" :title="(row as MenuItem).route_name || '-'">
            {{ (row as MenuItem).route_name || '-' }}
          </span>
        </template>
        <template #permission_char="{ row }">
          <span class="single-line-text" :title="(row as MenuItem).permission_char || '-'">
            {{ (row as MenuItem).permission_char || '-' }}
          </span>
        </template>
        <template #status="{ row }">
          <BaseSwitch
            :disabled="!canUpdateMenu"
            :loading="statusLoadingIDs.includes((row as MenuItem).id)"
            :model-value="(row as MenuItem).status === 1"
            @update:model-value="updateStatus((row as MenuItem), $event)"
          />
        </template>
        <template v-if="canManageMenus" #actions="{ row }">
          <div class="row-actions">
            <BaseButton v-if="canUpdateMenu" size="sm" type="default" @click="openEditDialog((row as MenuItem).id)">
              <BaseIcon name="edit" :size="14" />
              {{ t('common.edit') }}
            </BaseButton>
            <BaseButton v-if="canDeleteMenu" size="sm" type="text" @click="removeMenu(row as MenuItem)">
              <BaseIcon name="trash" :size="14" />
              {{ t('common.delete') }}
            </BaseButton>
          </div>
        </template>
      </DataTable>
    </SectionCard>

    <MenuFormDialog
      v-model="dialogVisible"
      :loading="submitting"
      :menu="currentMenu"
      :menus="allMenus"
      @submit="submitForm"
    />
  </div>
</template>

<style scoped>
.management-page {
  display: flex;
  flex-direction: column;
  height: 100%;
  min-height: 0;
}

.management-card {
  flex: 1;
  min-height: 0;
  overflow: hidden;
}

.cell-stack {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.cell-stack span {
  color: var(--color-text-muted);
  font-size: 13px;
}

.tree-cell {
  display: flex;
  align-items: flex-start;
  gap: 10px;
}

.tree-cell__toggle {
  width: 16px;
  height: 16px;
  margin-top: 4px;
  border: none;
  background: transparent;
  padding: 0;
  color: var(--color-text-muted);
  cursor: pointer;
  flex: none;
}

.tree-cell__toggle-icon {
  transition: transform var(--transition-base);
}

.tree-cell__toggle-icon.is-expanded {
  transform: rotate(0deg);
}

.tree-cell__toggle-icon:not(.is-expanded) {
  transform: rotate(-90deg);
}

.tree-cell__branch {
  width: 16px;
  height: 12px;
  margin-top: 5px;
  border-left: 1px solid var(--color-border-strong);
  border-bottom: 1px solid var(--color-border-strong);
  border-bottom-left-radius: 6px;
  flex: none;
}

.row-actions {
  display: flex;
  flex-wrap: nowrap;
  gap: 8px;
  justify-content: flex-end;
  white-space: nowrap;
}

.single-line-text {
  display: inline-block;
  max-width: 100%;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

:deep(.data-table__td) {
  align-items: center;
}

:deep(.data-table__td:first-child) {
  align-items: flex-start;
}

</style>


