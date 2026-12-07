import { z } from 'zod'
import type { components } from '@/api/schema.gen'
import { api } from '@/lib/api'

export type Post = components['schemas']['Post']
export type CreatePostRequest = components['schemas']['CreatePostRequest']

const postSchema: z.ZodType<Post> = z.object({
  id: z.uuid(),
  user_id: z.uuid(),
  title: z.string(),
  slug: z.string(),
  body: z.string(),
  tags: z.array(z.string()),
  published_at: z.string().nullable(),
  created_at: z.string(),
  updated_at: z.string(),
})

export async function createPost(input: CreatePostRequest) {
  const json = await api<unknown>('/v1/admin/posts', {
    method: 'POST',
    body: JSON.stringify(input),
  })
  return postSchema.parse(json)
}
