const baseUrl = import.meta.env.VITE_API_URL ?? ''

export async function api<T>(
  path: string,
  options: RequestInit = {},
): Promise<T> {
  const headers = new Headers(options.headers)
  if (options.body) {
    headers.set('Content-Type', 'application/json')
  }

  const response = await fetch(baseUrl + path, { ...options, headers })

  if (!response.ok) {
    let message = `Request failed (${response.status})`
    try {
      const problem = await response.json()
      message = problem.detail ?? message
    } catch {
      // the body wasn't JSON, so keep the default message
    }
    throw new Error(message)
  }

  return response.json()
}
