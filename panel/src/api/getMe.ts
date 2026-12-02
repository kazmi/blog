import { z } from 'zod'
import type { components } from '@/api/schema.gen'
import { api } from '@/lib/api'

export type Me = components['schemas']['MeResponse']

const meSchema: z.ZodType<Me> = z.object({
  id: z.uuidv7(),
  display_name: z.string(),
  email: z.string(),
  created_at: z.string(),
})

export async function getMe() {
  const json = await api<unknown>('/v1/me')
  return meSchema.parse(json)
}
