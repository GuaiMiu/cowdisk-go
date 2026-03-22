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
import { formatBytes, formatStorageUsage } from '@/utils/format'

import UserFormDialog from '../components/UserFormDialog.vue'
import { useUserManagement } from '../composables/useUserManagement'

import type { UserItem } from '@/types/admin'
import type { DataTableColumn } from '@/types/table'

const { t } = useI18n()
const { hasAnyPerm, hasPerm } = usePermission()
const {
  changePage,
  changePageSize,
  currentUser,
  dialogVisible,
  disableSelectedUsers,
  filters,
  isCurrentUser,
  loading,
  openCreateDialog,
  openEditDialog,
  pageState,
  resetFilters,
  removeSelectedUsers,
  removeUser,
  roleMap,
  roles,
  selectedRowKeys,
  statusLoadingIDs,
  submitForm,
  submitting,
  updateStatus,
  loadUsers,
} = useUserManagement()

const canCreateUser = computed(() => hasPerm('system:user:create'))
const canUpdateUser = computed(() => hasPerm('system:user:update'))
const canDeleteUser = computed(() => hasPerm('system:user:delete'))
const canBulkDisableUsers = computed(() => hasPerm('system:user:update'))
const canSelectUsers = computed(() => hasAnyPerm(['system:user:update', 'system:user:delete']))
const canManageUsers = computed(() => canUpdateUser.value || canDeleteUser.value)

const columns = computed<DataTableColumn[]>(() => [
  {
    key: 'username',
    label: t('userManagement.table.columns.username'),
    minWidth: 220,
    sorter: true,
    defaultSortOrder: 'asc',
  },
  { key: 'email', label: t('userManagement.table.columns.email'), minWidth: 220, sorter: true },
  { key: 'roles', label: t('userManagement.table.columns.roles'), minWidth: 220 },
  {
    key: 'quota',
    label: t('userManagement.table.columns.quota'),
    width: 160,
    align: 'right',
    sorter: (left, right) => ((left as UserItem).used_space || 0) - ((right as UserItem).used_space || 0),
  },
  { key: 'status', label: t('userManagement.table.columns.status'), width: 120, align: 'center', sorter: true },
  ...(canManageUsers.value
    ? [{
        key: 'actions',
        label: t('userManagement.table.columns.actions'),
        minWidth: 180,
      } satisfies DataTableColumn]
    : []),
])

const statusOptions = computed(() => [
  { label: t('userManagement.filters.allStatus'), value: '' },
  { label: t('userManagement.status.enabled'), value: '1' },
  { label: t('userManagement.status.disabled'), value: '0' },
])

const permissionLevelOptions = computed(() => [
  { label: t('userManagement.filters.allPermissionLevels'), value: '' },
  { label: t('userManagement.filters.superAdmin'), value: 'true' },
  { label: t('userManagement.filters.normalAdmin'), value: 'false' },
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
            :placeholder="t('userManagement.filters.keywordPlaceholder')"
            @enter="loadUsers"
          />
          <BaseSelect v-model="filters.status" class="management-toolbar__select" :options="statusOptions" />
          <BaseSelect
            v-model="filters.is_superuser"
            class="management-toolbar__select"
            :options="permissionLevelOptions"
          />
          <BaseDateRangePicker v-model="filters.date_range" class="management-toolbar__date-range" />
          <div class="management-toolbar__spacer" />
          <BaseButton class="management-toolbar__query" type="default" @click="resetFilters">
            <BaseIcon name="reset" :size="15" />
            {{ t('common.reset') }}
          </BaseButton>
          <BaseButton class="management-toolbar__query" type="default" @click="loadUsers">
            <BaseIcon name="search" :size="15" />
            {{ t('common.query') }}
          </BaseButton>
        </div>
        <div class="management-toolbar__row management-toolbar__row--actions">
          <BaseButton
            v-if="canBulkDisableUsers"
            :disabled="selectedRowKeys.length === 0"
            type="default"
            @click="disableSelectedUsers"
          >
            <BaseIcon name="ban" :size="15" />
            {{ t('common.disableSelected', { count: selectedRowKeys.length }) }}
          </BaseButton>
          <BaseButton v-if="canDeleteUser" :disabled="selectedRowKeys.length === 0" type="text" @click="removeSelectedUsers">
            <BaseIcon name="trash" :size="15" />
            {{ t('common.deleteSelected', { count: selectedRowKeys.length }) }}
          </BaseButton>
          <div class="management-toolbar__spacer" />
          <BaseButton v-if="canCreateUser" class="management-toolbar__primary" type="primary" @click="openCreateDialog">
            <BaseIcon name="plus" :size="15" />
            {{ t('common.createUser') }}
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
        :selectable="canSelectUsers"
      >
        <template #username="{ row }">
          <div class="cell-stack">
            <strong>{{ (row as UserItem).username }}</strong>
            <span>{{ (row as UserItem).nickname || t('userManagement.table.notSetNickname') }}</span>
          </div>
        </template>
        <template #email="{ row }">
          <span class="single-line-text" :title="(row as UserItem).email">
            {{ (row as UserItem).email }}
          </span>
        </template>
        <template #roles="{ row }">
          <div
            class="role-list"
            :title="(row as UserItem).role_ids.map((roleId) => roleMap.get(roleId) || t('userManagement.table.roleFallback', { id: roleId })).join('、')"
          >
            <span v-for="roleId in (row as UserItem).role_ids.slice(0, 3)" :key="roleId">
              {{ roleMap.get(roleId) || t('userManagement.table.roleFallback', { id: roleId }) }}
            </span>
            <span v-if="(row as UserItem).role_ids.length > 3">+{{ (row as UserItem).role_ids.length - 3 }}</span>
          </div>
        </template>
        <template #quota="{ row }">
          <span
            class="quota-text"
            :title="formatStorageUsage((row as UserItem).used_space, (row as UserItem).total_space)"
          >
            {{ formatBytes((row as UserItem).used_space) }}
            <span class="quota-text__divider">/</span>
            {{ formatBytes((row as UserItem).total_space) }}
          </span>
        </template>
        <template #status="{ row }">
          <BaseSwitch
            :disabled="!canUpdateUser || isCurrentUser(row as UserItem)"
            :loading="statusLoadingIDs.includes((row as UserItem).id)"
            :model-value="(row as UserItem).status === 1"
            :title="isCurrentUser(row as UserItem) ? t('userManagement.messages.currentUserLocked') : undefined"
            @update:model-value="updateStatus((row as UserItem), $event ? 1 : 0)"
          />
        </template>
        <template v-if="canManageUsers" #actions="{ row }">
          <div class="row-actions">
            <BaseButton v-if="canUpdateUser" size="sm" type="default" @click="openEditDialog((row as UserItem).id)">
              <BaseIcon name="edit" :size="14" />
              {{ t('common.edit') }}
            </BaseButton>
            <BaseButton v-if="canDeleteUser" size="sm" type="text" @click="removeUser(row as UserItem)">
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

    <UserFormDialog
      v-model="dialogVisible"
      :loading="submitting"
      :roles="roles"
      :user="currentUser"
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

.quota-text {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  white-space: nowrap;
}

.quota-text__divider {
  color: var(--color-text-subtle);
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


