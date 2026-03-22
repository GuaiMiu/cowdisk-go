import type { DataTableColumn, SortOrder, SortState } from '@/types/table'

export interface ResolvedColumn extends DataTableColumn {
  left?: number
  right?: number
}

const DEFAULT_COLUMN_WIDTH = 140

export const normalizeColumnSize = (value?: number | string) => {
  if (value === undefined) {
    return ''
  }

  return typeof value === 'number' ? `${value}px` : value
}

export const estimateColumnWidth = (column: DataTableColumn) => {
  const source = column.width ?? column.minWidth

  if (typeof source === 'number') {
    return source
  }

  if (typeof source === 'string') {
    const parsed = Number.parseFloat(source)
    return Number.isFinite(parsed) ? parsed : DEFAULT_COLUMN_WIDTH
  }

  return DEFAULT_COLUMN_WIDTH
}

export const buildGridTemplateColumns = (columns: DataTableColumn[]) => {
  return columns
    .map((column) => {
      if (column.width !== undefined) {
        return normalizeColumnSize(column.width)
      }

      if (column.minWidth !== undefined) {
        return `minmax(${normalizeColumnSize(column.minWidth)}, 1fr)`
      }

      return `minmax(${DEFAULT_COLUMN_WIDTH}px, 1fr)`
    })
    .join(' ')
}

export const resolveFixedColumns = (columns: DataTableColumn[]) => {
  const leftOffsets = new Map<number, number>()
  const rightOffsets = new Map<number, number>()
  let left = 0
  let right = 0

  columns.forEach((column, index) => {
    if (column.fixed === 'left') {
      leftOffsets.set(index, left)
      left += estimateColumnWidth(column)
    }
  })

  for (let index = columns.length - 1; index >= 0; index -= 1) {
    const column = columns[index]
    if (!column) {
      continue
    }

    if (column.fixed === 'right') {
      rightOffsets.set(index, right)
      right += estimateColumnWidth(column)
    }
  }

  return columns.map((column, index) => ({
    ...column,
    left: leftOffsets.get(index),
    right: rightOffsets.get(index),
  })) as ResolvedColumn[]
}

const compareValue = (left: unknown, right: unknown) => {
  if (typeof left === 'number' && typeof right === 'number') {
    return left - right
  }

  return String(left ?? '').localeCompare(String(right ?? ''), 'zh-CN')
}

export const sortRows = (rows: unknown[], columns: DataTableColumn[], sortState: SortState | null) => {
  if (!sortState) {
    return rows
  }

  const column = columns.find((item) => item.key === sortState.key)
  if (!column?.sorter) {
    return rows
  }

  const nextRows = [...rows]
  const customSorter = column.sorter
  const comparator =
    typeof customSorter === 'function'
      ? (left: unknown, right: unknown) => customSorter(left, right)
      : (left: unknown, right: unknown) => {
          const field = column.sortField || column.key
          return compareValue(
            (left as Record<string, unknown>)?.[field],
            (right as Record<string, unknown>)?.[field],
          )
        }

  nextRows.sort((left, right) => {
    const result = comparator(left, right)
    return sortState.order === 'asc' ? result : -result
  })

  return nextRows
}

export const resolveDefaultSortState = (columns: DataTableColumn[]): SortState | null => {
  const target = columns.find((column) => column.sorter && column.defaultSortOrder)

  if (!target?.defaultSortOrder) {
    return null
  }

  return {
    key: target.key,
    order: target.defaultSortOrder as SortOrder,
  }
}


