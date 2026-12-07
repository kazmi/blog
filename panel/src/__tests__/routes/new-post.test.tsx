import { describe, expect, it } from 'vitest'
import { screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { renderApp } from '@/test/renderApp'
import { fetchMocker } from '@/test/fetchMocker'
import { setToken } from '@/lib/token'

const post = {
  id: '01a24541-7a9b-7b06-b3a2-9726c2ac9b05',
  user_id: '01a208ae-af5f-7b26-a665-181ee1a5639d',
  title: 'Hello, world',
  slug: 'hello-world',
  body: '# Hello',
  tags: ['go', 'sql'],
  published_at: null,
  created_at: '2026-12-07T08:00:00Z',
  updated_at: '2026-12-07T08:00:00Z',
}

describe('create post page', () => {
  it('creates a post and opens it', async () => {
    setToken('abc')
    fetchMocker.mockResponseOnce(JSON.stringify(post), { status: 201 }) // POST
    fetchMocker.mockResponseOnce(JSON.stringify(post)) // GET the new post
    const user = userEvent.setup()
    const router = renderApp('/posts/new')

    await user.type(await screen.findByLabelText('Title'), 'Hello, world')
    await user.type(screen.getByLabelText('Body (Markdown)'), '# Hello')
    await user.type(screen.getByLabelText('Tags (comma separated)'), 'go, sql')
    await user.click(screen.getByRole('button', { name: 'Create post' }))

    expect(
      await screen.findByRole('heading', { name: 'Hello, world' }),
    ).toBeInTheDocument()
    expect(router.state.location.pathname).toBe(`/posts/${post.id}`)

    const [url, init] = fetchMocker.mock.calls[0]
    expect(url).toBe('/v1/admin/posts')
    expect(init?.method).toBe('POST')
    expect(JSON.parse(String(init?.body))).toEqual({
      title: 'Hello, world',
      body: '# Hello',
      tags: ['go', 'sql'],
      published: false,
    })
  })
})
