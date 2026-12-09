import { getMe } from '@/api/getMe'
import { useQueryClient } from '@tanstack/react-query'
import { postLogin } from '@/api/postLogin'
import { postLogout } from '@/api/postLogout'
import { AuthContext } from '@/context/authContext'
import { waitForRefresh } from '@/lib/api'
import { clearToken, setToken } from '@/lib/token'
import type { LoginRequest } from '@/schemas/login'
import { type ReactNode } from 'react'

export function AuthProvider({ children }: { children: ReactNode }) {
  const queryClient = useQueryClient()

  async function signIn(credentials: LoginRequest) {
    const { token } = await postLogin(credentials)
    setToken(token)
    try {
      queryClient.setQueryData(['me'], await getMe())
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
    }
  }

  return <AuthContext value={{ signIn, signOut }}>{children}</AuthContext>
}
