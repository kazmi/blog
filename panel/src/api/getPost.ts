import { z } from 'zod'
import type { components } from './schema.gen'
import { api } from '@/lib/api'

export type Post = components['schemas']['Post']

export const postSchema: z.ZodType<Post> = z.object({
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

export async function getPost(id: string) {
  const json = await api<unknown>(`/v1/admin/posts/${id}`)
  return postSchema.parse(json)
}
