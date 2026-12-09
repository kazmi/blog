import { getMe, type Me } from '@/api/getMe'
import { postLogin } from '@/api/postLogin'
import { postLogout } from '@/api/postLogout'
import { AuthContext } from '@/context/authContext'
import { waitForRefresh } from '@/lib/api'
import { clearToken, setToken } from '@/lib/token'
import type { LoginRequest } from '@/schemas/login'
import { useState, type ReactNode } from 'react'

export function AuthProvider({ children }: { children: ReactNode }) {
  const [user, setUser] = useState<Me | null>(null)

  async function signIn(credentials: LoginRequest) {
    const { token } = await postLogin(credentials)
    setToken(token)
    try {
      setUser(await getMe())
    } catch (error) {
      clearToken()
      throw error
    }
  }

  async function signOut() {
    // Logout must send the newest refresh cookie, and clearToken() must run
    // after a running refresh has stored its token.
    await waitForRefresh()
    try {
      await postLogout()
    } catch {
      // The request failed, so the server may still hold the session.
      // The browser still signs the user out.
    } finally {
      clearToken()
      setUser(null)
    }
  }

  return <AuthContext value={{ user, signIn, signOut }}>{children}</AuthContext>
}
