import { z } from 'zod'
import { clearToken, getToken, setToken } from '@/lib/token'
import type { components } from '@/api/schema.gen'

const baseUrl = import.meta.env.VITE_API_URL ?? ''

const problemSchema = z.object({
  type: z.string(),
  title: z.string(),
  status: z.number(),
  detail: z.string().optional(),
  instance: z.string().optional(),
  errors: z
    .array(z.object({ pointer: z.string(), detail: z.string() }))
    .optional(),
})

export type Problem = z.infer<typeof problemSchema>

export class ApiError extends Error {
  status: number
  problem: Problem | null

  constructor(status: number, problem: Problem | null) {
    super(problem?.detail ?? problem?.title ?? `Request failed (${status})`)
    this.name = 'ApiError'
    this.status = status
    this.problem = problem
  }
}

export async function api<T>(
  path: string,
  options: RequestInit = {},
  retried = false,
): Promise<T> {
  const headers = new Headers(options.headers)
  if (options.body) {
    headers.set('Content-Type', 'application/json')
  }

  const token = getToken()
  if (token) {
    headers.set('Authorization', `Bearer ${token}`)
  }

  const response = await fetch(baseUrl + path, {
    credentials: 'include',
    ...options,
    headers,
  })

  const isAuthRoute = path.startsWith('/v1/auth/')
  if (response.status === 401 && !isAuthRoute && !retried) {
    let refreshed = false
    try {
      await refreshToken()
      refreshed = true
    } catch {
      // The session is over: throw the original 401 below.
      clearToken()
    }

    if (refreshed) {
      return api<T>(path, options, true)
    }
  }

  if (!response.ok) {
    const body = await response.json().catch(() => null)
    const parsed = problemSchema.safeParse(body)
    throw new ApiError(response.status, parsed.success ? parsed.data : null)
  }

  if (response.status === 204) {
    return undefined as T
  }

  return response.json()
}

type TokenResponse = components['schemas']['TokenResponse']

const tokenResponseSchema: z.ZodType<TokenResponse> = z.object({
  token: z.string(),
  expires_in: z.number(),
})

let refreshing: Promise<string> | null = null

// Uses the httpOnly refresh cookie. Shared so that parallel 401s start only
// one refresh: refresh tokens are single-use.
export function refreshToken() {
  refreshing ??= api<unknown>('/v1/auth/refresh', { method: 'POST' })
    .then((json) => {
      const { token } = tokenResponseSchema.parse(json)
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
