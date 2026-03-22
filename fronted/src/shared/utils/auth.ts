const ACCESS_TOKEN_KEY = 'cowdisk.token'

export const getAccessToken = () => {
  if (typeof window === 'undefined') {
    return ''
  }

  // 登录模块后续接入时沿用同一存储键，避免重复改请求层。
  return window.localStorage.getItem(ACCESS_TOKEN_KEY) || ''
}

export const setAccessToken = (token: string) => {
  if (typeof window === 'undefined') {
    return
  }

  window.localStorage.setItem(ACCESS_TOKEN_KEY, token)
}

export const clearAccessToken = () => {
  if (typeof window === 'undefined') {
    return
  }

  window.localStorage.removeItem(ACCESS_TOKEN_KEY)
}


