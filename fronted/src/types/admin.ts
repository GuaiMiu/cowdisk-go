import type { PageResult } from './api'
import type { AppIconName } from './icon'

export interface UserItem {
  id: number
  username: string
  email: string
  nickname: string
  status: number
  is_superuser: boolean
  total_space: number
  used_space: number
  avatar_path: string
  role_ids: number[]
}

export interface RoleItem {
  id: number
  name: string
  permission_char: string
  status: number
  description: string
  menu_ids: number[]
}

export interface MenuItem {
  id: number
  parent_id: number
  name: string
  type: number
  route_name: string
  router_path: string
  component_path: string
  icon: string
  redirect: string
  permission_char: string
  category: string
  sort: number
  keep_alive: boolean
  status: number
  description: string
}

export interface UserListQuery {
  page: number
  page_size: number
  keyword?: string
  status?: number
  is_superuser?: boolean
  start_date?: string
  end_date?: string
}

export interface RoleListQuery {
  page: number
  page_size: number
  keyword?: string
  status?: number
  start_date?: string
  end_date?: string
}

export interface MenuListQuery {
  page: number
  page_size: number
  keyword?: string
  status?: number
  type?: number
  parent_id?: number
  category?: string
  start_date?: string
  end_date?: string
}

export interface CreateUserRequest {
  username: string
  email: string
  password: string
  nickname: string
  status: number
  is_superuser: boolean
  total_space: number
  role_ids: number[]
}

export interface UpdateUserRequest extends CreateUserRequest {
  used_space: number
  avatar_path: string
}

export interface CreateRoleRequest {
  name: string
  status: number
  description: string
  menu_ids: number[]
}

export interface UpdateRoleRequest extends CreateRoleRequest {}

export interface CreateMenuRequest {
  parent_id: number
  name: string
  type: number
  route_name: string
  router_path: string
  component_path: string
  icon: AppIconName
  redirect: string
  permission_char: string
  category: string
  sort: number
  keep_alive: boolean
  status: number
  description: string
}

export interface UpdateMenuRequest extends CreateMenuRequest {}

export interface BatchDeleteRequest {
  ids: number[]
}

export interface BatchStatusRequest {
  ids: number[]
  status: number
}

export type UserPage = PageResult<UserItem>
export type RolePage = PageResult<RoleItem>
export type MenuPage = PageResult<MenuItem>


