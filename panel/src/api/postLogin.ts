import { z } from 'zod'
import type { LoginRequest } from '@/schemas/login'
import { api } from '@/lib/api'

const loginResponseSchema = z.object({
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
