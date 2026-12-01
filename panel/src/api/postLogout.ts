import { api } from '@/lib/api'

export async function postLogout() {
  return api<void>('/v1/auth/logout', { method: 'POST' })
}
