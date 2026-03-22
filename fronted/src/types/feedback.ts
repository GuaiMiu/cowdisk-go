export type FeedbackTone = 'error' | 'info' | 'success' | 'warning'

export interface MessageOptions {
  duration?: number
  text: string
  tone?: FeedbackTone
}

export interface NotificationOptions extends MessageOptions {
  description?: string
  title: string
}

export interface MessageItem extends Required<MessageOptions> {
  id: number
}

export interface NotificationItem extends Required<NotificationOptions> {
  id: number
}


