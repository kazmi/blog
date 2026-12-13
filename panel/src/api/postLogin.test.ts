import { describe, expect, it } from 'vitest'
import { postLogin } from '@/api/postLogin'
import { fetchMocker } from '@/test/fetchMocker'

const credentials = {
  email: 'sam@example.com',
  password: 'secret',
  turnstile_token: 'test-token',
}

describe('postLogin', () => {
  it('sends the credentials and returns the token', async () => {
    fetchMocker.mockResponseOnce(
      JSON.stringify({ token: 'abc', expires_in: 900 }),
    )

    const result = await postLogin(credentials)

    expect(result).toEqual({ token: 'abc', expires_in: 900 })
    expect(fetchMocker).toHaveBeenCalledWith(
      '/v1/auth/login',
      expect.objectContaining({
        method: 'POST',
        body: JSON.stringify(credentials),
      }),
    )
  })

  it('throws the API message when the credentials are wrong', async () => {
    fetchMocker.mockResponseOnce(
      JSON.stringify({
        type: 'about:blank',
        title: 'Unauthorized',
        status: 401,
        detail: 'Invalid email or password',
      }),
      { status: 401 },
    )

    await expect(postLogin(credentials)).rejects.toThrow(
      'Invalid email or password',
    )
  })

  it('rejects a response that is not the expected shape', async () => {
    fetchMocker.mockResponseOnce(JSON.stringify({ unexpected: true }))

    await expect(postLogin(credentials)).rejects.toThrow()
  })
})
