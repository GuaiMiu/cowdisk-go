import { reactive } from 'vue'

interface ConfirmState {
  cancelText: string
  confirmText: string
  description: string
  open: boolean
  title: string
}

const defaultState = (): ConfirmState => ({
  cancelText: '取消',
  confirmText: '确认',
  description: '',
  open: false,
  title: '',
})

export const confirmState = reactive(defaultState())

let resolver: ((value: boolean) => void) | null = null

export const openConfirm = (options: Partial<Omit<ConfirmState, 'open'>>) => {
  Object.assign(confirmState, defaultState(), options, { open: true })

  return new Promise<boolean>((resolve) => {
    resolver = resolve
  })
}

export const resolveConfirm = (value: boolean) => {
  confirmState.open = false
  resolver?.(value)
  resolver = null
}


