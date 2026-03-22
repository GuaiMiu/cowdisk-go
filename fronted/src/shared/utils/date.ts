export interface RelativeDateRange {
  endDate: string
  startDate: string
}

export const padDateValue = (value: number) => String(value).padStart(2, '0')

export const formatDateValue = (date: Date) => {
  return `${date.getFullYear()}-${padDateValue(date.getMonth() + 1)}-${padDateValue(date.getDate())}`
}

export const parseDateValue = (value?: string | null) => {
  if (!value) {
    return null
  }

  const match = /^(\d{4})-(\d{2})-(\d{2})$/.exec(value)

  if (!match) {
    return null
  }

  const [, year, month, day] = match
  const date = new Date(Number(year), Number(month) - 1, Number(day))

  return Number.isNaN(date.getTime()) ? null : date
}

export const getMonthStart = (value: Date | string | null | undefined) => {
  const parsed = value instanceof Date ? value : parseDateValue(value)
  const baseDate = parsed || new Date()

  return new Date(baseDate.getFullYear(), baseDate.getMonth(), 1)
}

export const addCalendarMonths = (date: Date, offset: number) => {
  return new Date(date.getFullYear(), date.getMonth() + offset, 1)
}

export const createRelativeDateRange = (daysBack: number): RelativeDateRange => {
  const endDate = new Date()
  const startDate = new Date()

  // 近 N 天统一按“包含今天”口径生成，避免不同页面出现时间定义不一致。
  startDate.setDate(endDate.getDate() - Math.max(daysBack - 1, 0))

  return {
    startDate: formatDateValue(startDate),
    endDate: formatDateValue(endDate),
  }
}
