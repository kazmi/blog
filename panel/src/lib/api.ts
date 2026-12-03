import { z } from 'zod'
import { getToken } from '@/lib/token'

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
