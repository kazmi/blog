import { describe, expect, it } from 'vitest'
import { postLogout } from '@/api/postLogout'
import { fetchMocker } from '@/test/fetchMocker'

describe('postLogout', () => {
  it('sends a POST to the logout endpoint', async () => {
    fetchMocker.mockResolvedValueOnce(new Response(null, { status: 204 }))

    await postLogout()

    expect(fetchMocker).toHaveBeenCalledWith(
      '/v1/auth/logout',
      expect.objectContaining({ method: 'POST' }),
    )
  })
})
