import type { components } from '@/api/schema.gen'
import { api } from '@/lib/api'
import z from 'zod'

export type Post = components['schemas']['Post']
export type UpdatePostRequest = components['schemas']['UpdatePostRequest']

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

export async function updatePost(id: string, input: UpdatePostRequest) {
  const json = await api<unknown>(`/v1/admin/posts/${id}`, {
    method: 'PATCH',
    body: JSON.stringify(input),
  })
  return postSchema.parse(json)
}
