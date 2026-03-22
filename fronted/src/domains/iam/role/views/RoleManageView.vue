<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

import { usePermission } from '@/app/composables/usePermission'
import DataTable from '@/shared/components/DataTable.vue'
import PaginationBar from '@/shared/components/PaginationBar.vue'
import SearchInput from '@/shared/components/SearchInput.vue'
import SectionCard from '@/shared/components/SectionCard.vue'
import BaseButton from '@/shared/components/base/BaseButton.vue'
import BaseDateRangePicker from '@/shared/components/base/BaseDateRangePicker.vue'
import BaseIcon from '@/shared/components/base/BaseIcon.vue'
import BaseSelect from '@/shared/components/base/BaseSelect.vue'
import BaseSwitch from '@/shared/components/base/BaseSwitch.vue'

import RoleFormDialog from '../components/RoleFormDialog.vue'
import { useRoleManagement } from '../composables/useRoleManagement'

import type { RoleItem } from '@/types/admin'
import type { DataTableColumn } from '@/types/table'

const { t } = useI18n()
const { hasAnyPerm, hasPerm } = usePermission()
const {
  changePage,
  changePageSize,
  currentRole,
  dialogVisible,
  disableSelectedRoles,
  filters,
  loading,
  loadRoles,
  menuMap,
  menus,
  openCreateDialog,
  openEditDialog,
  pageState,
  resetFilters,
  removeRole,
  removeSelectedRoles,
  selectedRowKeys,
  statusLoadingIDs,
  submitForm,
  submitting,
  updateStatus,
} = useRoleManagement()

const canCreateRole = computed(() => hasPerm('system:role:create'))
const canUpdateRole = computed(() => hasAnyPerm(['system:role:update', 'system:role:assign']))
const canDeleteRole = computed(() => hasPerm('system:role:delete'))
const canBulkDisableRoles = computed(() => hasPerm('system:role:update'))
const canSelectRoles = computed(() => hasAnyPerm(['system:role:update', 'system:role:delete']))
const canManageRoles = computed(() => canUpdateRole.value || canDeleteRole.value)

const columns = computed<DataTableColumn[]>(() => [
  {
    key: 'name',
    label: t('roleManagement.table.columns.name'),
    minWidth: 220,
    sorter: true,
    defaultSortOrder: 'asc',
  },
  { key: 'permission_char', label: t('roleManagement.table.columns.permissionChar'), minWidth: 220 },
  { key: 'menus', label: t('roleManagement.table.columns.menus'), minWidth: 240 },
  { key: 'status', label: t('roleManagement.table.columns.status'), width: 120, align: 'center', sorter: true },
  ...(canManageRoles.value
    ? [{
        key: 'actions',
        label: t('roleManagement.table.columns.actions'),
        minWidth: 180,
      } satisfies DataTableColumn]
    : []),
])

const statusOptions = computed(() => [
  { label: t('roleManagement.filters.allStatus'), value: '' },
  { label: t('roleManagement.status.enabled'), value: '1' },
  { label: t('roleManagement.status.disabled'), value: '0' },
])
</script>

<template>
  <div class="management-page">
    <SectionCard class="management-card">
      <div class="management-toolbar">
        <div class="management-toolbar__row management-toolbar__row--filters">
          <SearchInput
            v-model="filters.keyword"
            class="management-toolbar__search"
            :placeholder="t('roleManagement.filters.keywordPlaceholder')"
            @enter="loadRoles"
          />
          <BaseSelect v-model="filters.status" class="management-toolbar__select" :options="statusOptions" />
          <BaseDateRangePicker v-model="filters.date_range" class="management-toolbar__date-range" />
          <div class="management-toolbar__spacer" />
          <BaseButton class="management-toolbar__query" type="default" @click="resetFilters">
            <BaseIcon name="reset" :size="15" />
            {{ t('common.reset') }}
          </BaseButton>
          <BaseButton class="management-toolbar__query" type="default" @click="loadRoles">
            <BaseIcon name="search" :size="15" />
            {{ t('common.query') }}
          </BaseButton>
        </div>
        <div class="management-toolbar__row management-toolbar__row--actions">
          <BaseButton
            v-if="canBulkDisableRoles"
            :disabled="selectedRowKeys.length === 0"
            type="default"
            @click="disableSelectedRoles"
          >
            <BaseIcon name="ban" :size="15" />
            {{ t('common.disableSelected', { count: selectedRowKeys.length }) }}
          </BaseButton>
          <BaseButton v-if="canDeleteRole" :disabled="selectedRowKeys.length === 0" type="text" @click="removeSelectedRoles">
            <BaseIcon name="trash" :size="15" />
            {{ t('common.deleteSelected', { count: selectedRowKeys.length }) }}
          </BaseButton>
          <div class="management-toolbar__spacer" />
          <BaseButton v-if="canCreateRole" class="management-toolbar__primary" type="primary" @click="openCreateDialog">
            <BaseIcon name="plus" :size="15" />
            {{ t('common.createRole') }}
          </BaseButton>
        </div>
      </div>
      <DataTable
        v-model:selected-row-keys="selectedRowKeys"
        :columns="columns"
        fill
        :loading="loading"
        row-key="id"
        :rows="pageState.list"
        :selectable="canSelectRoles"
      >
        <template #name="{ row }">
          <div class="cell-stack">
            <strong>{{ (row as RoleItem).name }}</strong>
            <span>{{ (row as RoleItem).description || t('roleManagement.table.noDescription') }}</span>
          </div>
        </template>
        <template #permission_char="{ row }">
          <span class="single-line-text" :title="(row as RoleItem).permission_char || '-'">
            {{ (row as RoleItem).permission_char || '-' }}
          </span>
        </template>
        <template #menus="{ row }">
          <div
            class="role-list"
            :title="(row as RoleItem).menu_ids.map((menuId) => menuMap.get(menuId) || t('roleManagement.table.menuFallback', { id: menuId })).join('、')"
          >
            <span v-for="menuId in (row as RoleItem).menu_ids.slice(0, 3)" :key="menuId">
              {{ menuMap.get(menuId) || t('roleManagement.table.menuFallback', { id: menuId }) }}
            </span>
            <span v-if="(row as RoleItem).menu_ids.length > 3">+{{ (row as RoleItem).menu_ids.length - 3 }}</span>
          </div>
        </template>
        <template #status="{ row }">
          <BaseSwitch
            :disabled="!canBulkDisableRoles"
            :loading="statusLoadingIDs.includes((row as RoleItem).id)"
            :model-value="(row as RoleItem).status === 1"
            @update:model-value="updateStatus((row as RoleItem), $event ? 1 : 0)"
          />
        </template>
        <template v-if="canManageRoles" #actions="{ row }">
          <div class="row-actions">
            <BaseButton v-if="canUpdateRole" size="sm" type="default" @click="openEditDialog((row as RoleItem).id)">
              <BaseIcon name="edit" :size="14" />
              {{ t('common.edit') }}
            </BaseButton>
            <BaseButton v-if="canDeleteRole" size="sm" type="text" @click="removeRole(row as RoleItem)">
              <BaseIcon name="trash" :size="14" />
              {{ t('common.delete') }}
            </BaseButton>
          </div>
        </template>
      </DataTable>

      <PaginationBar
        :page="pageState.page"
        :page-size="pageState.page_size"
        :total="pageState.total"
        @change="changePage"
        @page-size-change="changePageSize"
      />
    </SectionCard>

    <RoleFormDialog
      v-model="dialogVisible"
      :loading="submitting"
      :menus="menus"
      :role="currentRole"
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

.role-list {
  display: flex;
  align-items: center;
  gap: 8px;
  overflow: hidden;
  white-space: nowrap;
}

.role-list span {
  flex: none;
  padding: 4px 8px;
  border-radius: 999px;
  background: var(--color-surface-soft);
  color: var(--color-text-muted);
  font-size: 12px;
}

.single-line-text {
  display: inline-block;
  max-width: 100%;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.row-actions {
  display: flex;
  flex-wrap: nowrap;
  gap: 8px;
  white-space: nowrap;
}

:deep(.data-table__td) {
  align-items: center;
}

:deep(.data-table__td:first-child) {
  align-items: flex-start;
}

</style>


