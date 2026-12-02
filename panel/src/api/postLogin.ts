import { z } from 'zod'
import type { components } from '@/api/schema.gen'
import { api } from '@/lib/api'

type LoginRequest = components['schemas']['LoginRequest']
type TokenResponse = components['schemas']['TokenResponse']

const loginResponseSchema: z.ZodType<TokenResponse> = z.object({
  token: z.string(),
  expires_in: z.number(),
})

export async function postLogin(credentials: LoginRequest) {
  const json = await api<unknown>('/v1/auth/login', {
    method: 'POST',
    body: JSON.stringify(credentials),
  })

  return loginResponseSchema.parse(json)
}
