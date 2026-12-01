import { getMe, type Me } from '@/api/getMe'
import { postLogin } from '@/api/postLogin'
import { AuthContext } from '@/context/authContext'
import { clearToken, setToken } from '@/lib/token'
import type { LoginRequest } from '@/schemas/login'
import { useState, type ReactNode } from 'react'

export function AuthProvider({ children }: { children: ReactNode }) {
  const [user, setUser] = useState<Me | null>(null)

  async function signIn(credentials: LoginRequest) {
    const { token } = await postLogin(credentials)
    setToken(token)
    setUser(await getMe())
  }

  function signOut() {
    clearToken()
    setUser(null)
  }

  return <AuthContext value={{ user, signIn, signOut }}>{children}</AuthContext>
}
