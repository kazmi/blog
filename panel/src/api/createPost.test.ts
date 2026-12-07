import { describe, expect, it } from 'vitest'
import { createPost } from '@/api/createPost'
import { ApiError } from '@/lib/api'
import { fetchMocker } from '@/test/fetchMocker'

const input = {
  title: 'Hello, world',
  body: '# Hello',
  tags: ['go'],
  published: false,
}

const post = {
  id: '01a24541-7a9b-7b06-b3a2-9726c2ac9b05',
  user_id: '01a208ae-af5f-7b26-a665-181ee1a5639d',
  title: 'Hello, world',
  slug: 'hello-world',
  body: '# Hello',
  tags: ['go'],
  published_at: null,
  created_at: '2026-12-05T08:10:48Z',
  updated_at: '2026-12-05T08:10:48Z',
}

describe('createPost', () => {
  it('sends the post and returns the created one', async () => {
    fetchMocker.mockResponseOnce(JSON.stringify(post), { status: 201 })

    const result = await createPost(input)

    expect(result).toEqual(post)
    expect(fetchMocker).toHaveBeenCalledWith(
      '/v1/admin/posts',
      expect.objectContaining({
        method: 'POST',
        body: JSON.stringify(input),
      }),
    )
  })

  it('throws the field errors when the API rejects the post', async () => {
    fetchMocker.mockResponseOnce(
      JSON.stringify({
        type: 'about:blank',
        title: 'Unprocessable Entity',
        status: 422,
        detail: 'Validation errors',
        errors: [{ pointer: '#/title', detail: 'must be provided' }],
      }),
      { status: 422 },
    )

    const error = await createPost(input).catch((e: unknown) => e)

    expect(error).toBeInstanceOf(ApiError)
    expect((error as ApiError).problem?.errors).toEqual([
      { pointer: '#/title', detail: 'must be provided' },
    ])
  })

  it('rejects a response that is not a post', async () => {
    fetchMocker.mockResponseOnce(JSON.stringify({ ...post, id: undefined }))

    await expect(createPost(input)).rejects.toThrow()
  })
})
