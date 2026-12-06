import { z } from 'zod'
import type { components } from './schema.gen'
import { api } from '@/lib/api'

export type PostSummary = components['schemas']['PostSummary']
export type PostList = components['schemas']['PostList']

const postSummarySchema: z.ZodType<PostSummary> = z.object({
  id: z.uuid(),
  user_id: z.uuid(),
  title: z.string(),
  slug: z.string(),
  tags: z.array(z.string()),
  published_at: z.string().nullable(),
  created_at: z.string(),
  updated_at: z.string(),
})

const postListSchema: z.ZodType<PostList> = z.object({
  posts: z.array(postSummarySchema),
  total: z.number().int(),
})

export type ListPostsParams = {
  page: number
  pageSize: number
  deleted?: boolean
}

export async function listPosts({ page, pageSize, deleted }: ListPostsParams) {
  const params = new URLSearchParams({
    page: String(page),
    page_size: String(pageSize),
  })
  if (deleted) {
    params.set('deleted', 'true')
  }

  const json = await api<unknown>(`/v1/admin/posts?${params}`)
  return postListSchema.parse(json)
}
