import { describe, expect, it } from 'vitest'
import { fetchMocker } from '@/test/fetchMocker'
import { getMe } from '@/api/getMe'

fetchMocker.enableMocks()

describe('getMe', () => {
  it('fetches the current user', async () => {
    const user = {
      id: '1',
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
})
