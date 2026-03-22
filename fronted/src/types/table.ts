export type SortOrder = 'asc' | 'desc'

export interface DataTableColumn {
  align?: 'center' | 'left' | 'right'
  defaultSortOrder?: SortOrder
  fixed?: 'left' | 'right'
  key: string
  label: string
  minWidth?: number | string
  sortField?: string
  sorter?: boolean | ((left: unknown, right: unknown) => number)
  width?: number | string
}

export type RowKey = number | string

export interface ScrollState {
  clientHeight: number
  clientWidth: number
  scrollHeight: number
  scrollLeft: number
  scrollTop: number
  scrollWidth: number
}

export interface SortState {
  key: string
  order: SortOrder
}


