import { z } from 'zod'
import { pageSizeOptions } from '@/components/data-table-features'

export const postsSearchSchema = z.object({
  page: z.number().int().min(1).optional().catch(undefined),
  page_size: z.literal(pageSizeOptions).optional().catch(undefined),
})

export const postFormSchema = z.object({
  title: z
    .string()
    .trim()
    .min(1, 'Enter a title')
    .max(200, 'Use 200 characters or fewer'),
  body: z.string().refine((s) => s.trim() !== '', 'Write the post'),
  tags: z.string(),
  visibility: z.enum(['draft', 'published']),
})

export type PostFormValues = z.infer<typeof postFormSchema>
