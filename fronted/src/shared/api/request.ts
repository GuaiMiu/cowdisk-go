import axios from 'axios'
import type { AxiosRequestConfig, AxiosResponse } from 'axios'

import { http } from '@/shared/api/http'
import { AppRequestError } from '@/shared/api/error'
import type { ApiResponse } from '@/types/api'

const unwrapResponse = <T>(response: AxiosResponse<ApiResponse<T>>) => {
  const payload = response.data

  // 统一在请求层校验业务响应结构，避免上层重复拆 data.data。
  if (typeof payload.code === 'number' && payload.code !== 0) {
    throw new AppRequestError(payload.message || 'Request failed', payload.code)
  }

  return payload.data
}

const rethrowAppError = (error: unknown): never => {
  if (axios.isAxiosError<ApiResponse<unknown>>(error)) {
    const payload = error.response?.data

    if (payload && typeof payload.code === 'number' && payload.code !== 0) {
      throw new AppRequestError(payload.message || 'Request failed', payload.code)
    }
  }

  throw error
}

export const getRequest = async <T>(url: string, config?: AxiosRequestConfig): Promise<T> => {
  try {
    const response = await http.get<ApiResponse<T>>(url, config)
    return unwrapResponse(response)
  } catch (error) {
    return rethrowAppError(error)
  }
}

export const postRequest = async <T>(url: string, data?: unknown, config?: AxiosRequestConfig): Promise<T> => {
  try {
    const response = await http.post<ApiResponse<T>>(url, data, config)
    return unwrapResponse(response)
  } catch (error) {
    return rethrowAppError(error)
  }
}

export const putRequest = async <T>(url: string, data?: unknown, config?: AxiosRequestConfig): Promise<T> => {
  try {
    const response = await http.put<ApiResponse<T>>(url, data, config)
    return unwrapResponse(response)
  } catch (error) {
    return rethrowAppError(error)
  }
}

export const patchRequest = async <T>(url: string, data?: unknown, config?: AxiosRequestConfig): Promise<T> => {
  try {
    const response = await http.patch<ApiResponse<T>>(url, data, config)
    return unwrapResponse(response)
  } catch (error) {
    return rethrowAppError(error)
  }
}

export const deleteRequest = async <T>(url: string, config?: AxiosRequestConfig): Promise<T> => {
  try {
    const response = await http.delete<ApiResponse<T>>(url, config)
    return unwrapResponse(response)
  } catch (error) {
    return rethrowAppError(error)
  }
}


