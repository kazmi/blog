import { describe, expect, it } from 'vitest'
import { postRefresh } from '@/api/postRefresh'
import { fetchMocker } from '@/test/fetchMocker'

describe('postRefresh', () => {
  it('returns a new access token', async () => {
    fetchMocker.mockResponseOnce(
      JSON.stringify({ token: 'abc', expires_in: 900 }),
    )

    expect(await postRefresh()).toEqual({ token: 'abc', expires_in: 900 })
    expect(fetchMocker).toHaveBeenCalledWith(
      '/v1/auth/refresh',
      expect.objectContaining({ method: 'POST', credentials: 'include' }),
    )
  })
})
