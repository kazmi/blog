import { describe, expect, it } from 'vitest'
import { fetchMocker } from '@/test/fetchMocker'
import { api } from '@/lib/api'

fetchMocker.enableMocks()

describe('api', () => {
  it('returns the parsed JSON body', async () => {
    fetchMocker.mockResponse(JSON.stringify({ display_name: 'Sam' }))

    const data = await api<{ display_name: string }>('/v1/me')

    expect(data).toEqual({ display_name: 'Sam' })
  })

  it('throws the problem detail from an error response', async () => {
    fetchMocker.mockResponseOnce(
      JSON.stringify({ detail: 'You must be authenticated' }),
      { status: 401 },
    )

    await expect(api('/v1/me')).rejects.toThrow('You must be authenticated')
  })

  it('throws a generic message when the error body is not JSON', async () => {
    fetchMocker.mockResponseOnce('<html>Bad Gateway</html>', { status: 502 })

    await expect(api('/v1/me')).rejects.toThrow('Request failed (502)')
  })
})
