import { deleteRequest, getRequest, patchRequest, postRequest, putRequest } from '@/shared/api/request'
import type {
  BatchDeleteRequest,
  BatchStatusRequest,
  CreateRoleRequest,
  RoleItem,
  RoleListQuery,
  RolePage,
  UpdateRoleRequest,
} from '@/types/admin'

export const listRoles = async (params: Partial<RoleListQuery>) => {
  return getRequest<RolePage>('/admin/roles', { params })
}

export const getRole = async (id: number) => {
  return getRequest<RoleItem>(`/admin/roles/${id}`)
}

export const createRole = async (payload: CreateRoleRequest) => {
  return postRequest<RoleItem>('/admin/roles', payload)
}

export const updateRole = async (id: number, payload: UpdateRoleRequest) => {
  return putRequest<RoleItem>(`/admin/roles/${id}`, payload)
}

export const deleteRole = async (id: number) => {
  return deleteRequest<{ deleted: boolean }>(`/admin/roles/${id}`)
}

export const batchDeleteRoles = async (payload: BatchDeleteRequest) => {
  return deleteRequest<{ deleted_count: number }>('/admin/roles', {
    data: payload,
  })
}

export const batchUpdateRolesStatus = async (payload: BatchStatusRequest) => {
  return patchRequest<{ updated_count: number }>('/admin/roles/status', payload)
}


