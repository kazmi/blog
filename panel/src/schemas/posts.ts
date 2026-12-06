import { z } from 'zod'
import { pageSizeOptions } from '@/components/data-table-features'

export const postsSearchSchema = z.object({
  page: z.number().int().min(1).optional().catch(undefined),
  page_size: z.literal(pageSizeOptions).optional().catch(undefined),
})
