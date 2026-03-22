import { deleteRequest, getRequest, patchRequest, postRequest, putRequest } from '@/shared/api/request'
import type {
  BatchDeleteRequest,
  BatchStatusRequest,
  CreateMenuRequest,
  MenuItem,
  MenuListQuery,
  MenuPage,
  UpdateMenuRequest,
} from '@/types/admin'

export const listMenus = async (params: Partial<MenuListQuery>) => {
  return getRequest<MenuPage>('/admin/menus', { params })
}

export const getMenu = async (id: number) => {
  return getRequest<MenuItem>(`/admin/menus/${id}`)
}

export const createMenu = async (payload: CreateMenuRequest) => {
  return postRequest<MenuItem>('/admin/menus', payload)
}

export const updateMenu = async (id: number, payload: UpdateMenuRequest) => {
  return putRequest<MenuItem>(`/admin/menus/${id}`, payload)
}

export const deleteMenu = async (id: number) => {
  return deleteRequest<{ deleted: boolean }>(`/admin/menus/${id}`)
}

export const batchDeleteMenus = async (payload: BatchDeleteRequest) => {
  return deleteRequest<{ deleted_count: number }>('/admin/menus', {
    data: payload,
  })
}

export const batchUpdateMenusStatus = async (payload: BatchStatusRequest) => {
  return patchRequest<{ updated_count: number }>('/admin/menus/status', payload)
}


