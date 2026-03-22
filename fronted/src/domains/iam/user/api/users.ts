import { deleteRequest, getRequest, patchRequest, postRequest, putRequest } from '@/shared/api/request'
import type {
  BatchDeleteRequest,
  BatchStatusRequest,
  CreateUserRequest,
  UpdateUserRequest,
  UserItem,
  UserPage,
  UserListQuery,
} from '@/types/admin'

export const listUsers = async (params: Partial<UserListQuery>) => {
  return getRequest<UserPage>('/admin/users', { params })
}

export const getUser = async (id: number) => {
  return getRequest<UserItem>(`/admin/users/${id}`)
}

export const createUser = async (payload: CreateUserRequest) => {
  return postRequest<UserItem>('/admin/users', payload)
}

export const updateUser = async (id: number, payload: UpdateUserRequest) => {
  return putRequest<UserItem>(`/admin/users/${id}`, payload)
}

export const deleteUser = async (id: number) => {
  return deleteRequest<{ deleted: boolean }>(`/admin/users/${id}`)
}

export const batchDeleteUsers = async (payload: BatchDeleteRequest) => {
  return deleteRequest<{ deleted_count: number }>('/admin/users', {
    data: payload,
  })
}

export const batchUpdateUsersStatus = async (payload: BatchStatusRequest) => {
  return patchRequest<{ updated_count: number }>('/admin/users/status', payload)
}


