import { describe, expect, it, vi } from 'vitest'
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

describe('edit post page', () => {
  it('fills in the post, saves the changes and opens it', async () => {
    setToken('abc')
    const updated = { ...post, title: 'Hello again', slug: 'hello-again' }
    fetchMocker.mockResponseOnce(JSON.stringify(post)) // load the post
    fetchMocker.mockResponseOnce(JSON.stringify(updated)) // PATCH
    fetchMocker.mockResponse(JSON.stringify(updated)) // any reload after saving
    const user = userEvent.setup()
    renderApp(`/posts/${post.id}/edit`)

    const title = await screen.findByLabelText('Title')
    expect(title).toHaveValue('Hello, world')
    expect(screen.getByLabelText('Tags')).toHaveValue('go, sql')

    await user.clear(title)
    await user.type(title, 'Hello again')
    await user.click(screen.getByRole('button', { name: 'Save changes' }))

    expect(
      await screen.findByRole('heading', { name: 'Hello again' }),
    ).toBeInTheDocument()
    const [, init] = fetchMocker.mock.calls[1]
    expect(init?.method).toBe('PATCH')
    expect(JSON.parse(init?.body as string)).toEqual({
      title: 'Hello again',
      body: '# Hello',
      tags: ['go', 'sql'],
      published: false,
    })
  })

  it('shows when the post does not exist', async () => {
    setToken('abc')
    fetchMocker.mockResponseOnce(
      JSON.stringify({
        type: 'about:blank',
        title: 'Not Found',
        status: 404,
        detail: 'The requested resource could not be found',
      }),
      { status: 404 },
    )
    renderApp(`/posts/${post.id}/edit`)

    expect(await screen.findByText('Post not found.')).toBeInTheDocument()
    expect(
      screen.getByRole('link', { name: 'Back to blog posts' }),
    ).toBeInTheDocument()
  })

  it('loads the post again after Try again', async () => {
    setToken('abc')
    vi.spyOn(console, 'error').mockImplementation(() => {})
    fetchMocker.mockResponseOnce(
      JSON.stringify({
        type: 'about:blank',
        title: 'Internal Server Error',
        status: 500,
        detail: 'The server encountered a problem',
      }),
      { status: 500 },
    )
    fetchMocker.mockResponseOnce(JSON.stringify(post))
    const user = userEvent.setup()
    renderApp(`/posts/${post.id}/edit`)

    expect(await screen.findByRole('alert')).toHaveTextContent(
      'The server encountered a problem',
    )
    await user.click(screen.getByRole('button', { name: 'Try again' }))

    expect(await screen.findByLabelText('Title')).toHaveValue('Hello, world')
  })
})
