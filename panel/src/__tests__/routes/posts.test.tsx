import { describe, expect, it, vi } from 'vitest'
import { screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { renderApp } from '@/test/renderApp'
import { fetchMocker } from '@/test/fetchMocker'
import { setToken } from '@/lib/token'

function post(n: number, published = true) {
  return {
    id: `01a24541-7a9b-7b06-b3a2-${String(n).padStart(12, '0')}`,
    user_id: '01a208ae-af5f-7b26-a665-181ee1a5639d',
    title: `Post ${n}`,
    slug: `post-${n}`,
    tags: ['go', 'sql'],
    published_at: published ? '2026-12-05T10:00:00Z' : null,
    created_at: '2026-12-05T08:00:00Z',
    updated_at: '2026-12-05T10:00:00Z',
  }
}

const serverError = JSON.stringify({
  type: 'about:blank',
  title: 'Internal Server Error',
  status: 500,
  detail: 'The server encountered a problem',
})

describe('blog posts page', () => {
  it('lists posts in a table', async () => {
    setToken('abc')
    fetchMocker.mockResponseOnce(
      JSON.stringify({ posts: [post(1), post(2, false)], total: 2 }),
    )
    renderApp('/posts')

    const rows = within(await screen.findByRole('grid')).getAllByRole('row')
    expect(rows).toHaveLength(3) // header + 2 posts
    expect(within(rows[1]).getByText('Post 1')).toBeInTheDocument()
    expect(within(rows[1]).getByText('Published')).toBeInTheDocument()
    expect(within(rows[1]).getByText('go, sql')).toBeInTheDocument()
    expect(within(rows[2]).getByText('Draft')).toBeInTheDocument()
  })

  it('shows an empty state', async () => {
    setToken('abc')
    fetchMocker.mockResponseOnce(JSON.stringify({ posts: [], total: 0 }))
    renderApp('/posts')

    expect(await screen.findByText('There are no results.')).toBeInTheDocument()
  })

  it('shows the API error and loads again after Try again', async () => {
    setToken('abc')
    vi.spyOn(console, 'error').mockImplementation(() => {})
    fetchMocker.mockResponseOnce(serverError, { status: 500 })
    fetchMocker.mockResponseOnce(JSON.stringify({ posts: [post(1)], total: 1 }))
    const user = userEvent.setup()
    renderApp('/posts')

    expect(await screen.findByRole('alert')).toHaveTextContent(
      'The server encountered a problem',
    )

    await user.click(screen.getByRole('button', { name: 'Try again' }))

    expect(await screen.findByText('Post 1')).toBeInTheDocument()
  })

  it('loads the page from the URL', async () => {
    setToken('abc')
    fetchMocker.mockResponseOnce(
      JSON.stringify({ posts: [post(21)], total: 21 }),
    )
    renderApp('/posts?page=2')

    expect(await screen.findByText('Post 21')).toBeInTheDocument()
    expect(fetchMocker).toHaveBeenCalledWith(
      '/v1/admin/posts?page=2&page_size=20',
      expect.anything(),
    )
  })

  it('falls back to the first page for a bad page number', async () => {
    setToken('abc')
    fetchMocker.mockResponseOnce(JSON.stringify({ posts: [post(1)], total: 1 }))
    renderApp('/posts?page=abc')

    expect(await screen.findByText('Post 1')).toBeInTheDocument()
    expect(fetchMocker).toHaveBeenCalledWith(
      '/v1/admin/posts?page=1&page_size=20',
      expect.anything(),
    )
  })
})
