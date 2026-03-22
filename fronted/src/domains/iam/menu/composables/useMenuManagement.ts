import { computed, onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'

import {
  batchUpdateMenusStatus,
  createMenu,
  deleteMenu,
  getMenu,
  listMenus,
  updateMenu,
} from '@/domains/iam/menu/api/menus'
import { buildDateRangeQuery } from '@/domains/iam/shared/query'
import { resolveRequestErrorMessage } from '@/shared/api/error'
import { openConfirm } from '@/shared/utils/confirm'
import { message, notification } from '@/shared/utils/feedback'

import type { MenuItem } from '@/types/admin'
import type { AppIconName } from '@/types/icon'

interface MenuFormPayload {
  category: string
  component_path: string
  description: string
  icon: AppIconName
  keep_alive: boolean
  name: string
  parent_id: number
  permission_char: string
  redirect: string
  route_name: string
  router_path: string
  sort: number
  status: number
  type: number
}

type TreeMenuRow = MenuItem & {
  hasChildren: boolean
  level: number
}

export const useMenuManagement = () => {
  const { t } = useI18n()

  const loading = ref(false)
  const submitting = ref(false)
  const dialogVisible = ref(false)
  const currentMenu = ref<MenuItem | null>(null)
  const errorMessage = ref('')
  const allMenus = ref<MenuItem[]>([])
  const expandedKeys = ref<number[]>([])
  const statusLoadingIDs = ref<number[]>([])

  const filters = reactive({
    keyword: '',
    status: '',
    type: '',
    date_range: null as [string, string] | null,
  })

  const menuMap = computed(() => {
    return new Map(allMenus.value.map((menu) => [menu.id, menu.name]))
  })

  const treeRows = computed<TreeMenuRow[]>(() => {
    const childrenMap = new Map<number, MenuItem[]>()

    allMenus.value.forEach((item) => {
      const siblings = childrenMap.get(item.parent_id) || []
      siblings.push(item)
      childrenMap.set(item.parent_id, siblings)
    })

    const flattenTree = (parentID: number, level: number): TreeMenuRow[] => {
      const children = (childrenMap.get(parentID) || []).sort((left, right) => left.sort - right.sort)
      return children.flatMap((child) => {
        const hasChildren = (childrenMap.get(child.id) || []).length > 0
        // 树表格通过 level 控制缩进，不再额外维护组件级树结构。
        const nextRows: TreeMenuRow[] = [{ ...child, hasChildren, level }]

        if (hasChildren && expandedKeys.value.includes(child.id)) {
          nextRows.push(...flattenTree(child.id, level + 1))
        }

        return nextRows
      })
    }

    return flattenTree(0, 0)
  })

  const syncExpandedKeys = () => {
    const nextExpanded = new Set<number>()
    const childCounts = new Map<number, number>()

    allMenus.value.forEach((item) => {
      childCounts.set(item.parent_id, (childCounts.get(item.parent_id) || 0) + 1)
    })

    allMenus.value.forEach((item) => {
      if ((childCounts.get(item.id) || 0) > 0 && (item.parent_id === 0 || expandedKeys.value.includes(item.id))) {
        nextExpanded.add(item.id)
      }
    })

    expandedKeys.value = Array.from(nextExpanded)
  }

  const toggleExpand = (menuID: number) => {
    const next = new Set(expandedKeys.value)
    if (next.has(menuID)) {
      next.delete(menuID)
    } else {
      next.add(menuID)
    }
    expandedKeys.value = Array.from(next)
  }

  const loadAllMenus = async () => {
    const response = await listMenus({
      page: 1,
      page_size: 500,
      keyword: filters.keyword || undefined,
      status: filters.status === '' ? undefined : Number(filters.status),
      type: filters.type === '' ? undefined : Number(filters.type),
      ...buildDateRangeQuery(filters.date_range),
    })
    allMenus.value = response.list
    syncExpandedKeys()
  }

  const loadMenus = async (silent = false) => {
    if (!silent) {
      loading.value = true
    }
    errorMessage.value = ''

    try {
      await loadAllMenus()
    } catch (error) {
      errorMessage.value = resolveRequestErrorMessage(error, t('menuManagement.messages.loadError'))
      notification.error(t('menuManagement.messages.loadError'), errorMessage.value)
    } finally {
      if (!silent) {
        loading.value = false
      }
    }
  }

  const openCreateDialog = () => {
    currentMenu.value = null
    dialogVisible.value = true
  }

  const openEditDialog = async (id: number) => {
    submitting.value = true

    try {
      currentMenu.value = await getMenu(id)
      dialogVisible.value = true
    } finally {
      submitting.value = false
    }
  }

  const submitForm = async (payload: Record<string, unknown>) => {
    const normalizedPayload = payload as unknown as MenuFormPayload
    submitting.value = true

    try {
      if (currentMenu.value) {
        await updateMenu(currentMenu.value.id, normalizedPayload)
      } else {
        await createMenu(normalizedPayload)
      }

      dialogVisible.value = false
      await loadMenus()
      notification.success(
        t(currentMenu.value ? 'menuManagement.messages.updateSuccess' : 'menuManagement.messages.createSuccess'),
        t('menuManagement.messages.listRefreshed'),
      )
    } catch (error) {
      errorMessage.value = resolveRequestErrorMessage(error, t('menuManagement.messages.saveError'))
      notification.error(t('menuManagement.messages.saveError'), errorMessage.value)
    } finally {
      submitting.value = false
    }
  }

  const updateStatus = async (menu: MenuItem, enabled: boolean) => {
    const nextStatus = enabled ? 1 : 0
    const nextLoadingIDs = new Set(statusLoadingIDs.value)
    nextLoadingIDs.add(menu.id)
    statusLoadingIDs.value = Array.from(nextLoadingIDs)
    const previousStatus = menu.status
    // 行内切换优先更新当前节点，避免频繁点击时整表进入重排抖动。
    menu.status = nextStatus

    try {
      await batchUpdateMenusStatus({ ids: [menu.id], status: nextStatus })
      await loadMenus(true)
      message.success(
        t(enabled ? 'menuManagement.messages.enableSuccess' : 'menuManagement.messages.disableSuccess'),
      )
    } catch (error) {
      menu.status = previousStatus
      errorMessage.value = resolveRequestErrorMessage(error, t('menuManagement.messages.updateStatusError'))
      notification.error(t('menuManagement.messages.updateStatusError'), errorMessage.value)
    } finally {
      nextLoadingIDs.delete(menu.id)
      statusLoadingIDs.value = Array.from(nextLoadingIDs)
    }
  }

  const removeMenu = async (menu: MenuItem) => {
    const confirmed = await openConfirm({
      description: t('menuManagement.confirm.delete.description', { name: menu.name }),
      title: t('menuManagement.confirm.delete.title', { name: menu.name }),
    })

    if (!confirmed) {
      return
    }

    await deleteMenu(menu.id)
    await loadMenus()
    notification.success(
      t('menuManagement.messages.deleteSuccess'),
      t('menuManagement.messages.deleteSuccessDescription', { name: menu.name }),
    )
  }

  const resetFilters = async () => {
    // 菜单页重置时只恢复筛选项，不额外修改树展开的交互状态。
    filters.keyword = ''
    filters.status = ''
    filters.type = ''
    filters.date_range = null
    await loadMenus()
  }

  onMounted(async () => {
    await loadMenus()
  })

  return {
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
  }
}


