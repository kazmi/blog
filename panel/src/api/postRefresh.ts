import { z } from 'zod'
import type { components } from '@/api/schema.gen'
import { api } from '@/lib/api'

type TokenResponse = components['schemas']['TokenResponse']

const tokenResponseSchema: z.ZodType<TokenResponse> = z.object({
  token: z.string(),
  expires_in: z.number(),
})

// Uses the httpOnly refresh cookie, so no body is needed
export async function postRefresh() {
  const json = await api<unknown>('/v1/auth/refresh', { method: 'POST' })
  return tokenResponseSchema.parse(json)
}
