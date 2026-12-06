import { z } from 'zod'

export const postsSearchSchema = z.object({
  page: z.number().int().min(1).optional().catch(undefined),
})

export type PostsSearch = z.infer<typeof postsSearchSchema>
