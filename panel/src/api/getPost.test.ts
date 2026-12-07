import { describe, expect, it } from 'vitest'
import { getPost } from './getPost'
import { ApiError } from '@/lib/api'
import { fetchMocker } from '@/test/fetchMocker'

const post = {
  id: '01a24541-7a9b-7b06-b3a2-9726c2ac9b05',
  user_id: '01a208ae-af5f-7b26-a665-181ee1a5639d',
  title: 'Hello, world',
  slug: 'hello-world',
  body: '# Hello',
  tags: ['go'],
  published_at: null,
  created_at: '2026-12-05T08:10:48Z',
  updated_at: '2026-12-05T10:03:19Z',
}

describe('getPost', () => {
  it('fetches a post by id', async () => {
    fetchMocker.mockResponseOnce(JSON.stringify(post))

    const result = await getPost(post.id)

    expect(result).toEqual(post)
    expect(fetchMocker).toHaveBeenCalledWith(
      `/v1/admin/posts/${post.id}`,
      expect.anything(),
    )
  })

  it('throws a 404 for an unknown post', async () => {
    fetchMocker.mockResponseOnce(
      JSON.stringify({
        type: 'about:blank',
        title: 'Not Found',
        status: 404,
        detail: 'The requested resource could not be found',
      }),
      { status: 404 },
    )

    const error = await getPost(post.id).catch((e: unknown) => e)

    expect(error).toBeInstanceOf(ApiError)
    expect((error as ApiError).status).toBe(404)
  })

  it('rejects a response without a body', async () => {
    fetchMocker.mockResponseOnce(JSON.stringify({ ...post, body: undefined }))

    await expect(getPost(post.id)).rejects.toThrow()
  })
})
