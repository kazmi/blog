import { describe, expect, it } from 'vitest'
import { fetchMocker } from '@/test/fetchMocker'
import { listPosts } from '@/api/listPosts'

fetchMocker.enableMocks()

const post = {
  id: '01a24541-7a9b-7b06-b3a2-9726c2ac9b05',
  user_id: '01a208ae-af5f-7b26-a665-181ee1a5639d',
  title: 'Hello, world',
  slug: 'hello-world',
  tags: ['go'],
  published_at: null,
  created_at: '2026-12-05T08:10:48Z',
  updated_at: '2026-12-05T10:03:19Z',
}

describe('listPosts', () => {
  it('fetches a page of posts', async () => {
    fetchMocker.mockResponseOnce(JSON.stringify({ posts: [post], total: 1 }))

    const list = await listPosts({ page: 2, pageSize: 10 })

    expect(list).toEqual({ posts: [post], total: 1 })
    expect(fetchMocker).toHaveBeenCalledWith(
      '/v1/admin/posts?page=2&page_size=10',
      expect.anything(),
    )
  })

  it('asks for the trash', async () => {
    fetchMocker.mockResponseOnce(JSON.stringify({ posts: [], total: 0 }))

    await listPosts({ page: 1, pageSize: 20, deleted: true })

    expect(fetchMocker).toHaveBeenCalledWith(
      '/v1/admin/posts?page=1&page_size=20&deleted=true',
      expect.anything(),
    )
  })

  it('rejects a response without total', async () => {
    fetchMocker.mockResponseOnce(JSON.stringify({ posts: [post], Total: 1 }))

    await expect(listPosts({ page: 1, pageSize: 20 })).rejects.toThrow()
  })
})
