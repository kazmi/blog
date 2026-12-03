import { describe, expect, it } from 'vitest'
import { fetchMocker } from '@/test/fetchMocker'
import { api, ApiError } from '@/lib/api'
import { setToken } from '@/lib/token'

fetchMocker.enableMocks()

describe('api', () => {
  it('returns the parsed JSON body', async () => {
    fetchMocker.mockResponse(JSON.stringify({ display_name: 'Sam' }))

    const data = await api<{ display_name: string }>('/v1/me')

    expect(data).toEqual({ display_name: 'Sam' })
  })

  it('throws the problem detail from an error response', async () => {
    fetchMocker.mockResponseOnce(
      JSON.stringify({
        type: 'about:blank',
        title: 'Unauthorized',
        status: 401,
        detail: 'You must be authenticated',
      }),
      { status: 401 },
    )

    await expect(api('/v1/me')).rejects.toThrow('You must be authenticated')
  })

  it('throws a generic message when the error body is not JSON', async () => {
    fetchMocker.mockResponseOnce('<html>Bad Gateway</html>', { status: 502 })

    await expect(api('/v1/me')).rejects.toThrow('Request failed (502)')
  })

  it('throws an ApiError with the problem details', async () => {
    fetchMocker.mockResponseOnce(
      JSON.stringify({
        type: 'about:blank',
        title: 'Unprocessable Entity',
        status: 422,
        detail: 'Validation errors',
        errors: [{ pointer: '#/email', detail: 'must be provided' }],
      }),
      { status: 422 },
    )

    const result = api('/v1/auth/login')

    await expect(result).rejects.toBeInstanceOf(ApiError)
    await expect(result).rejects.toMatchObject({
      status: 422,
      message: 'Validation errors',
      problem: { errors: [{ pointer: '#/email', detail: 'must be provided' }] },
    })
  })

  it('throws an ApiError without a problem when the body is not JSON', async () => {
    fetchMocker.mockResponseOnce('<html>Bad Gateway</html>', { status: 502 })

    const result = api('/v1/me')

    await expect(result).rejects.toBeInstanceOf(ApiError)
    await expect(result).rejects.toMatchObject({
      status: 502,
      problem: null,
      message: 'Request failed (502)',
    })
  })

  it('sends the access token when there is one', async () => {
    fetchMocker.mockResponse(JSON.stringify({}))
    setToken('abc')

    await api('/v1/me')

    const headers = fetchMocker.mock.calls[0][1]?.headers as Headers
    expect(headers.get('Authorization')).toBe('Bearer abc')
  })

  it('sends no Authorization header without a token', async () => {
    fetchMocker.mockResponse(JSON.stringify({}))

    await api('/v1/me')

    const headers = fetchMocker.mock.calls[0][1]?.headers as Headers
    expect(headers.get('Authorization')).toBeNull()
  })

  it('returns nothing for an empty 204 response', async () => {
    fetchMocker.mockResolvedValueOnce(new Response(null, { status: 204 }))

    await expect(
      api('/v1/auth/logout', { method: 'POST' }),
    ).resolves.toBeUndefined()
  })

  it('sends cookies with every request', async () => {
    fetchMocker.mockResponse(JSON.stringify({}))

    await api('/v1/me')

    expect(fetchMocker.mock.calls[0][1]?.credentials).toBe('include')
  })
})
