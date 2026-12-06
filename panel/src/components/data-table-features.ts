import {
  columnVisibilityFeature,
  rowPaginationFeature,
  tableFeatures,
} from '@tanstack/react-table'

export const features = tableFeatures({
  columnVisibilityFeature,
  rowPaginationFeature,
})

export type DataTableFeatures = typeof features

export const pageSizeOptions = [10, 20, 50, 100] as const
