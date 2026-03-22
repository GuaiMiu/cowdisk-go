import axios from 'axios'

import { getAccessToken } from '@/shared/utils/auth'

// 统一请求实例，后续前后台布局共享同一套请求基础设施。
export const http = axios.create({
  baseURL: '/api/v1',
  timeout: 15000,
})

http.interceptors.request.use((config) => {
  const token = getAccessToken()
  if (token) {
    config.headers.Authorization = `Bearer ${token}`
  }
  return config
})

http.interceptors.response.use(
  (response) => response,
  (error) => Promise.reject(error),
)


