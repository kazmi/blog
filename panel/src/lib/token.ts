import { postRefresh } from '@/api/postRefresh'

let accessToken: string | null = null

export function getToken() {
  return accessToken
}

export function setToken(token: string) {
  accessToken = token
}

export function clearToken() {
  accessToken = null
}

let refreshing: Promise<string> | null = null

export function refreshToken() {
  refreshing ??= postRefresh()
    .then(({ token }) => {
      setToken(token)
      return token
    })
    .finally(() => {
      refreshing = null
    })
  return refreshing
}

export async function waitForRefresh() {
  await refreshing?.catch(() => {})
}
