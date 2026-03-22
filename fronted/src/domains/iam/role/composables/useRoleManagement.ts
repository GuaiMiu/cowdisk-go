import { computed, onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'

import { listMenus } from '@/domains/iam/menu/api/menus'
import {
  batchDeleteRoles,
  batchUpdateRolesStatus,
  createRole,
  deleteRole,
  getRole,
  listRoles,
  updateRole,
} from '@/domains/iam/role/api/roles'
import { buildDateRangeQuery } from '@/domains/iam/shared/query'
import { resolveRequestErrorMessage } from '@/shared/api/error'
import { openConfirm } from '@/shared/utils/confirm'
import { message, notification } from '@/shared/utils/feedback'

import type { MenuItem, RoleItem } from '@/types/admin'

interface RoleFormPayload {
  description: string
  menu_ids: number[]
  name: string
  status: number
}

export const useRoleManagement = () => {
  const { t } = useI18n()

  const loading = ref(false)
  const submitting = ref(false)
  const dialogVisible = ref(false)
  const currentRole = ref<RoleItem | null>(null)
  const errorMessage = ref('')
  const menus = ref<MenuItem[]>([])
  const statusLoadingIDs = ref<number[]>([])
  const selectedRowKeys = ref<number[]>([])

  const filters = reactive({
    keyword: '',
    status: '',
    date_range: null as [string, string] | null,
    page: 1,
    page_size: 10,
  })

  const pageState = reactive({
    list: [] as RoleItem[],
    total: 0,
    page: 1,
    page_size: 10,
  })

  const menuMap = computed(() => {
    return new Map(menus.value.map((menu) => [menu.id, menu.name]))
  })

  const selectedRoles = computed(() => {
    const selectedKeySet = new Set(selectedRowKeys.value)
    return pageState.list.filter((role) => selectedKeySet.has(role.id))
  })

  const loadMenuOptions = async () => {
    const response = await listMenus({ page: 1, page_size: 300 })
    // 角色授权需要覆盖按钮级权限，不能在这里过滤动作节点。
    menus.value = response.list
  }

  const loadRoles = async (silent = false) => {
    if (!silent) {
      loading.value = true
    }
    errorMessage.value = ''

    try {
      const response = await listRoles({
        page: filters.page,
        page_size: filters.page_size,
        keyword: filters.keyword || undefined,
        status: filters.status === '' ? undefined : Number(filters.status),
        ...buildDateRangeQuery(filters.date_range),
      })

      pageState.list = response.list
      pageState.total = response.total
      pageState.page = response.page
      pageState.page_size = response.page_size
    } catch (error) {
      errorMessage.value = resolveRequestErrorMessage(error, t('roleManagement.messages.loadError'))
      notification.error(t('roleManagement.messages.loadError'), errorMessage.value)
    } finally {
      if (!silent) {
        loading.value = false
      }
    }
  }

  const openCreateDialog = () => {
    currentRole.value = null
    dialogVisible.value = true
  }

  const openEditDialog = async (id: number) => {
    submitting.value = true

    try {
      currentRole.value = await getRole(id)
      dialogVisible.value = true
    } finally {
      submitting.value = false
    }
  }

  const submitForm = async (payload: Record<string, unknown>) => {
    const normalizedPayload = payload as unknown as RoleFormPayload
    submitting.value = true

    try {
      if (currentRole.value) {
        await updateRole(currentRole.value.id, normalizedPayload)
      } else {
        await createRole(normalizedPayload)
      }

      dialogVisible.value = false
      await loadRoles()
      notification.success(
        t(currentRole.value ? 'roleManagement.messages.updateSuccess' : 'roleManagement.messages.createSuccess'),
        t('roleManagement.messages.listRefreshed'),
      )
    } catch (error) {
      errorMessage.value = resolveRequestErrorMessage(error, t('roleManagement.messages.saveError'))
      notification.error(t('roleManagement.messages.saveError'), errorMessage.value)
    } finally {
      submitting.value = false
    }
  }

  const updateStatus = async (role: RoleItem, nextStatus: number) => {
    const nextLoadingIDs = new Set(statusLoadingIDs.value)
    nextLoadingIDs.add(role.id)
    statusLoadingIDs.value = Array.from(nextLoadingIDs)
    const previousStatus = role.status
    // 行内开关先更新当前数据，避免频繁切换时整表反复重排。
    role.status = nextStatus

    try {
      await batchUpdateRolesStatus({ ids: [role.id], status: nextStatus })
      await loadRoles(true)
      message.success(
        t(nextStatus === 1 ? 'roleManagement.messages.enableSuccess' : 'roleManagement.messages.disableSuccess'),
      )
    } catch (error) {
      role.status = previousStatus
      errorMessage.value = resolveRequestErrorMessage(error, t('roleManagement.messages.updateStatusError'))
      notification.error(t('roleManagement.messages.updateStatusError'), errorMessage.value)
    } finally {
      nextLoadingIDs.delete(role.id)
      statusLoadingIDs.value = Array.from(nextLoadingIDs)
    }
  }

  const removeRole = async (role: RoleItem) => {
    const confirmed = await openConfirm({
      description: t('roleManagement.confirm.delete.description', { name: role.name }),
      title: t('roleManagement.confirm.delete.title', { name: role.name }),
    })

    if (!confirmed) {
      return
    }

    await deleteRole(role.id)
    await loadRoles()
    notification.success(
      t('roleManagement.messages.deleteSuccess'),
      t('roleManagement.messages.deleteSuccessDescription', { name: role.name }),
    )
  }

  const removeSelectedRoles = async () => {
    if (selectedRowKeys.value.length === 0) {
      return
    }

    const confirmed = await openConfirm({
      description: t('roleManagement.confirm.deleteSelected.description', { count: selectedRowKeys.value.length }),
      title: t('roleManagement.confirm.deleteSelected.title'),
    })

    if (!confirmed) {
      return
    }

    await batchDeleteRoles({ ids: selectedRowKeys.value })
    selectedRowKeys.value = []
    await loadRoles()
    notification.success(
      t('roleManagement.messages.batchDeleteSuccess'),
      t('roleManagement.messages.listRefreshed'),
    )
  }

  const disableSelectedRoles = async () => {
    if (selectedRoles.value.length === 0) {
      return
    }

    const confirmed = await openConfirm({
      description: t('roleManagement.confirm.disableSelected.description', { count: selectedRoles.value.length }),
      title: t('roleManagement.confirm.disableSelected.title'),
    })

    if (!confirmed) {
      return
    }

    await batchUpdateRolesStatus({ ids: selectedRoles.value.map((role) => role.id), status: 0 })
    selectedRowKeys.value = []
    await loadRoles()
    notification.success(
      t('roleManagement.messages.batchDisableSuccess'),
      t('roleManagement.messages.listRefreshed'),
    )
  }

  const changePage = async (page: number) => {
    filters.page = page
    await loadRoles()
  }

  const changePageSize = async (pageSize: number) => {
    // 切换每页条数后回到第一页，避免当前页码越界。
    filters.page = 1
    filters.page_size = pageSize
    await loadRoles()
  }

  const resetFilters = async () => {
    // 重置筛选条件时同步回到默认分页，避免残留页码影响结果。
    filters.keyword = ''
    filters.status = ''
    filters.date_range = null
    filters.page = 1
    filters.page_size = 10
    selectedRowKeys.value = []
    await loadRoles()
  }

  onMounted(async () => {
    // 页面初始化时并行拉取菜单选项和角色列表，减少授权弹窗首次等待。
    await Promise.all([loadMenuOptions(), loadRoles()])
  })

  return {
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
    removeRole,
    removeSelectedRoles,
    resetFilters,
    selectedRowKeys,
    statusLoadingIDs,
    submitForm,
    submitting,
    updateStatus,
  }
}


