import { describe, expect, it } from 'vitest'
import { fetchMocker } from '@/test/fetchMocker'
import { getMe } from '@/api/getMe'

fetchMocker.enableMocks()

describe('getMe', () => {
  it('fetches the current user', async () => {
    const user = {
      id: '0190a3c4-7b2e-7c3d-8a1f-5e6d7c8b9a0f',
      display_name: 'Sam',
      email: 'sam@example.com',
      created_at: '2026-01-01T00:00:00Z',
    }
    fetchMocker.mockResponseOnce(JSON.stringify(user))

    const me = await getMe()

    expect(me).toEqual(user)
    expect(fetchMocker).toHaveBeenCalledTimes(1)
    expect(fetchMocker).toHaveBeenCalledWith('/v1/me', expect.anything())
  })

  it('rejects when the response is not a user', async () => {
    fetchMocker.mockResponseOnce(JSON.stringify({ display_name: 'Sam' }))

    await expect(getMe()).rejects.toThrow()
  })
})
