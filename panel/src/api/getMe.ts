import { api } from '../lib/api'

export type Me = {
  id: string
  display_name: string
  email: string
  created_at: string
}

export function getMe() {
  return api<Me>('/v1/me')
}
