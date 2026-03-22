import { reactive } from 'vue'

import type {
  MessageItem,
  MessageOptions,
  NotificationItem,
  NotificationOptions,
} from '@/types/feedback'

let seed = 0

// 全局反馈队列挂在模块作用域，避免重复创建实例。
export const feedbackState = reactive({
  messages: [] as MessageItem[],
  notifications: [] as NotificationItem[],
})

const nextId = () => {
  seed += 1
  return seed
}

const removeMessage = (id: number) => {
  feedbackState.messages = feedbackState.messages.filter((item) => item.id !== id)
}

const removeNotification = (id: number) => {
  feedbackState.notifications = feedbackState.notifications.filter((item) => item.id !== id)
}

export const message = {
  open(options: MessageOptions) {
    const item: MessageItem = {
      duration: options.duration ?? 2400,
      id: nextId(),
      text: options.text,
      tone: options.tone ?? 'info',
    }

    feedbackState.messages.push(item)
    window.setTimeout(() => removeMessage(item.id), item.duration)
    return item.id
  },
  success(text: string, duration?: number) {
    return this.open({ duration, text, tone: 'success' })
  },
  error(text: string, duration?: number) {
    return this.open({ duration, text, tone: 'error' })
  },
  warning(text: string, duration?: number) {
    return this.open({ duration, text, tone: 'warning' })
  },
  info(text: string, duration?: number) {
    return this.open({ duration, text, tone: 'info' })
  },
  close(id: number) {
    removeMessage(id)
  },
}

export const notification = {
  open(options: NotificationOptions) {
    const item: NotificationItem = {
      description: options.description ?? '',
      duration: options.duration ?? 4200,
      id: nextId(),
      text: options.text,
      title: options.title,
      tone: options.tone ?? 'info',
    }

    feedbackState.notifications.push(item)
    window.setTimeout(() => removeNotification(item.id), item.duration)
    return item.id
  },
  success(title: string, description?: string, duration?: number) {
    return this.open({ description, duration, text: title, title, tone: 'success' })
  },
  error(title: string, description?: string, duration?: number) {
    return this.open({ description, duration, text: title, title, tone: 'error' })
  },
  warning(title: string, description?: string, duration?: number) {
    return this.open({ description, duration, text: title, title, tone: 'warning' })
  },
  info(title: string, description?: string, duration?: number) {
    return this.open({ description, duration, text: title, title, tone: 'info' })
  },
  close(id: number) {
    removeNotification(id)
  },
}


