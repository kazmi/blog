import { describe, expect, it } from 'vitest'
import { updatePost } from '@/api/updatePost'
import { fetchMocker } from '@/test/fetchMocker'

const post = {
  id: '01a24541-7a9b-7b06-b3a2-9726c2ac9b05',
  user_id: '01a208ae-af5f-7b26-a665-181ee1a5639d',
  title: 'Hello again',
  slug: 'hello-again',
  body: '# Hello',
  tags: ['go'],
  published_at: null,
  created_at: '2026-12-05T08:10:48Z',
  updated_at: '2026-12-09T08:10:48Z',
}

describe('updatePost', () => {
  it('sends the changes and returns the updated post', async () => {
    fetchMocker.mockResponseOnce(JSON.stringify(post))

    const result = await updatePost(post.id, { title: 'Hello again' })

    expect(result).toEqual(post)
    expect(fetchMocker).toHaveBeenCalledWith(
      `/v1/admin/posts/${post.id}`,
      expect.objectContaining({
        method: 'PATCH',
        body: JSON.stringify({ title: 'Hello again' }),
      }),
    )
  })
})
