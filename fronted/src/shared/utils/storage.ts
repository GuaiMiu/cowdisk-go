export const loadBoolean = (key: string, fallback = false) => {
  if (typeof window === 'undefined') {
    return fallback
  }

  const raw = window.localStorage.getItem(key)
  if (raw === null) {
    return fallback
  }

  return raw === 'true'
}

export const saveBoolean = (key: string, value: boolean) => {
  if (typeof window === 'undefined') {
    return
  }

  window.localStorage.setItem(key, String(value))
}

export const loadString = (key: string, fallback = '') => {
  if (typeof window === 'undefined') {
    return fallback
  }

  return window.localStorage.getItem(key) ?? fallback
}

export const saveString = (key: string, value: string) => {
  if (typeof window === 'undefined') {
    return
  }

  window.localStorage.setItem(key, value)
}


