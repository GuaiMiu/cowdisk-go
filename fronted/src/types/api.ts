export interface ApiResponse<T> {
  code: number
  data: T
  message: string
  timestamp: string
}

export interface PageResult<T> {
  list: T[]
  page: number
  page_size: number
  total: number
}


