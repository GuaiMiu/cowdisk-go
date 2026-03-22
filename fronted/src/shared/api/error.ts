import axios from 'axios'

// 统一描述接口错误，便于页面和业务层按同一结构读取提示信息。
export class AppRequestError extends Error {
  code?: number

  constructor(message: string, code?: number) {
    super(message)
    this.name = 'AppRequestError'
    this.code = code
  }
}

export const isAppRequestError = (error: unknown): error is AppRequestError => {
  return error instanceof AppRequestError
}

export const resolveRequestErrorMessage = (error: unknown, fallbackMessage: string) => {
  if (isAppRequestError(error)) {
    return error.message
  }

  if (axios.isAxiosError(error)) {
    return error.response?.data?.message || error.message
  }

  return fallbackMessage
}


