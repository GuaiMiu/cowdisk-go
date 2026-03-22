import { computed, onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'

import {
  batchDeleteUsers,
  batchUpdateUsersStatus,
  createUser,
  deleteUser,
  getUser,
  listUsers,
  updateUser,
} from '@/domains/iam/user/api/users'
import { listRoles } from '@/domains/iam/role/api/roles'
import { buildDateRangeQuery } from '@/domains/iam/shared/query'
import { useAuthStore } from '@/domains/identity/stores/auth'
import { resolveRequestErrorMessage } from '@/shared/api/error'
import { openConfirm } from '@/shared/utils/confirm'
import { message, notification } from '@/shared/utils/feedback'

import type { RoleItem, UserItem } from '@/types/admin'

interface UserFormPayload {
  avatar_path: string
  email: string
  is_superuser: boolean
  nickname: string
  password: string
  role_ids: number[]
  status: number
  total_space: number
  used_space: number
  username: string
}

export const useUserManagement = () => {
  const authStore = useAuthStore()
  const { t } = useI18n()

  const loading = ref(false)
  const submitting = ref(false)
  const dialogVisible = ref(false)
  const currentUser = ref<UserItem | null>(null)
  const errorMessage = ref('')
  const roles = ref<RoleItem[]>([])
  const statusLoadingIDs = ref<number[]>([])
  const selectedRowKeys = ref<number[]>([])

  const filters = reactive({
    keyword: '',
    status: '',
    is_superuser: '',
    date_range: null as [string, string] | null,
    page: 1,
    page_size: 10,
  })

  const pageState = reactive({
    list: [] as UserItem[],
    total: 0,
    page: 1,
    page_size: 10,
  })

  const roleMap = computed(() => {
    return new Map(roles.value.map((role) => [role.id, role.name]))
  })

  const selectedUsers = computed(() => {
    const selectedKeySet = new Set(selectedRowKeys.value)
    return pageState.list.filter((user) => selectedKeySet.has(user.id))
  })

  const isCurrentUser = (user: UserItem) => {
    return user.id === authStore.user?.id
  }

  const loadRoles = async () => {
    const response = await listRoles({ page: 1, page_size: 200 })
    roles.value = response.list
  }

  const loadUsers = async (silent = false) => {
    if (!silent) {
      loading.value = true
    }
    errorMessage.value = ''

    try {
      // 仅在筛选项存在时拼接查询参数，保持和后端接口一致。
      const response = await listUsers({
        page: filters.page,
        page_size: filters.page_size,
        keyword: filters.keyword || undefined,
        status: filters.status === '' ? undefined : Number(filters.status),
        is_superuser: filters.is_superuser === '' ? undefined : filters.is_superuser === 'true',
        ...buildDateRangeQuery(filters.date_range),
      })

      pageState.list = response.list
      pageState.total = response.total
      pageState.page = response.page
      pageState.page_size = response.page_size
    } catch (error) {
      errorMessage.value = resolveRequestErrorMessage(error, t('userManagement.messages.loadError'))
      notification.error(t('userManagement.messages.loadError'), errorMessage.value)
    } finally {
      if (!silent) {
        loading.value = false
      }
    }
  }

  const openCreateDialog = () => {
    currentUser.value = null
    dialogVisible.value = true
  }

  const openEditDialog = async (id: number) => {
    submitting.value = true

    try {
      currentUser.value = await getUser(id)
      dialogVisible.value = true
    } finally {
      submitting.value = false
    }
  }

  const submitForm = async (payload: Record<string, unknown>) => {
    const normalizedPayload = payload as unknown as UserFormPayload

    submitting.value = true

    try {
      if (currentUser.value) {
        await updateUser(currentUser.value.id, normalizedPayload)
      } else {
        await createUser(normalizedPayload)
      }

      dialogVisible.value = false
      await loadUsers()
      notification.success(
        t(currentUser.value ? 'userManagement.messages.updateSuccess' : 'userManagement.messages.createSuccess'),
        t('userManagement.messages.listRefreshed'),
      )
    } catch (error) {
      errorMessage.value = resolveRequestErrorMessage(error, t('userManagement.messages.saveError'))
      notification.error(t('userManagement.messages.saveError'), errorMessage.value)
    } finally {
      submitting.value = false
    }
  }

  const updateStatus = async (user: UserItem, nextStatus: number) => {
    const nextLoadingIDs = new Set(statusLoadingIDs.value)
    nextLoadingIDs.add(user.id)
    statusLoadingIDs.value = Array.from(nextLoadingIDs)
    const previousStatus = user.status
    // 行内开关先更新当前数据，避免频繁切换时整表反复重排。
    user.status = nextStatus

    try {
      await batchUpdateUsersStatus({ ids: [user.id], status: nextStatus })
      await loadUsers(true)
      message.success(
        t(nextStatus === 1 ? 'userManagement.messages.enableSuccess' : 'userManagement.messages.disableSuccess'),
      )
    } catch (error) {
      user.status = previousStatus
      errorMessage.value = resolveRequestErrorMessage(error, t('userManagement.messages.updateStatusError'))
      notification.error(t('userManagement.messages.updateStatusError'), errorMessage.value)
    } finally {
      nextLoadingIDs.delete(user.id)
      statusLoadingIDs.value = Array.from(nextLoadingIDs)
    }
  }

  const removeUser = async (user: UserItem) => {
    const confirmed = await openConfirm({
      description: t('userManagement.confirm.delete.description', { username: user.username }),
      title: t('userManagement.confirm.delete.title', { username: user.username }),
    })

    if (!confirmed) {
      return
    }

    await deleteUser(user.id)
    await loadUsers()
    notification.success(
      t('userManagement.messages.deleteSuccess'),
      t('userManagement.messages.deleteSuccessDescription', { username: user.username }),
    )
  }

  const removeSelectedUsers = async () => {
    if (selectedRowKeys.value.length === 0) {
      return
    }

    const confirmed = await openConfirm({
      description: t('userManagement.confirm.deleteSelected.description', { count: selectedRowKeys.value.length }),
      title: t('userManagement.confirm.deleteSelected.title'),
    })

    if (!confirmed) {
      return
    }

    await batchDeleteUsers({ ids: selectedRowKeys.value })
    selectedRowKeys.value = []
    await loadUsers()
    notification.success(
      t('userManagement.messages.batchDeleteSuccess'),
      t('userManagement.messages.listRefreshed'),
    )
  }

  const disableSelectedUsers = async () => {
    const targetIDs = selectedUsers.value
      .filter((user) => !isCurrentUser(user))
      .map((user) => user.id)

    if (targetIDs.length === 0) {
      message.error(t('userManagement.messages.disableSelectedEmpty'))
      return
    }

    const confirmed = await openConfirm({
      description: t('userManagement.confirm.disableSelected.description', { count: targetIDs.length }),
      title: t('userManagement.confirm.disableSelected.title'),
    })

    if (!confirmed) {
      return
    }

    await batchUpdateUsersStatus({ ids: targetIDs, status: 0 })
    selectedRowKeys.value = []
    await loadUsers()
    notification.success(
      t('userManagement.messages.batchDisableSuccess'),
      t('userManagement.messages.listRefreshed'),
    )
  }

  const changePage = async (page: number) => {
    filters.page = page
    await loadUsers()
  }

  const changePageSize = async (pageSize: number) => {
    // 切换每页条数后回到第一页，避免当前页码越界。
    filters.page = 1
    filters.page_size = pageSize
    await loadUsers()
  }

  const resetFilters = async () => {
    // 重置筛选条件时同步回到默认分页，避免残留页码影响结果。
    filters.keyword = ''
    filters.status = ''
    filters.is_superuser = ''
    filters.date_range = null
    filters.page = 1
    filters.page_size = 10
    selectedRowKeys.value = []
    await loadUsers()
  }

  onMounted(async () => {
    // 页面初始化时并行拉取角色选项和用户列表，减少首屏等待。
    await Promise.all([loadRoles(), loadUsers()])
  })

  return {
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
  }
}


