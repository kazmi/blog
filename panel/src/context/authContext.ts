import type { Me } from '@/api/getMe'
import type { LoginRequest } from '@/schemas/login'
import { createContext } from 'react'

export type AuthContextValue = {
  user: Me | null
  signIn: (credentials: LoginRequest) => Promise<void>
  signOut: () => Promise<void>
}

export const AuthContext = createContext<AuthContextValue | null>(null)
