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

  it('moves between pages', async () => {
    setToken('abc')
    const posts = Array.from({ length: 20 }, (_, i) => post(i + 1))
    fetchMocker.mockResponse(JSON.stringify({ posts, total: 45 }))
    const user = userEvent.setup()
    const router = renderApp('/posts')

    expect(await screen.findByText('Page 1 of 3')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Previous' })).toBeDisabled()

    await user.click(screen.getByRole('button', { name: 'Next' }))

    expect(await screen.findByText('Page 2 of 3')).toBeInTheDocument()
    expect(router.state.location.search).toEqual({ page: 2, page_size: 20 })
    expect(fetchMocker).toHaveBeenLastCalledWith(
      '/v1/admin/posts?page=2&page_size=20',
      expect.anything(),
    )

    await user.click(screen.getByRole('button', { name: 'Previous' }))

    expect(await screen.findByText('Page 1 of 3')).toBeInTheDocument()
    expect(router.state.location.search).toEqual({ page: 1, page_size: 20 })

    // Browser Back returns to page 2.
    router.history.back()

    expect(await screen.findByText('Page 2 of 3')).toBeInTheDocument()
  })

  it('disables Next on the last page', async () => {
    setToken('abc')
    fetchMocker.mockResponseOnce(
      JSON.stringify({ posts: [post(41)], total: 41 }),
    )
    renderApp('/posts?page=3')

    expect(await screen.findByText('Page 3 of 3')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Next' })).toBeDisabled()
  })

  it('changes the page size', async () => {
    setToken('abc')
    const posts = Array.from({ length: 20 }, (_, i) => post(i + 1))
    fetchMocker.mockResponse(JSON.stringify({ posts, total: 45 }))
    const user = userEvent.setup()
    const router = renderApp('/posts')

    await user.selectOptions(
      await screen.findByRole('combobox', { name: 'Rows per page' }),
      '50',
    )

    expect(await screen.findByText('Page 1 of 1')).toBeInTheDocument()
    expect(router.state.location.search).toEqual({ page: 1, page_size: 50 })
    expect(fetchMocker).toHaveBeenLastCalledWith(
      '/v1/admin/posts?page=1&page_size=50',
      expect.anything(),
    )
  })

  it('falls back to 20 rows for an unknown page size', async () => {
    setToken('abc')
    fetchMocker.mockResponseOnce(JSON.stringify({ posts: [post(1)], total: 1 }))
    renderApp('/posts?page_size=7')

    expect(await screen.findByText('Post 1')).toBeInTheDocument()
    expect(fetchMocker).toHaveBeenCalledWith(
      '/v1/admin/posts?page=1&page_size=20',
      expect.anything(),
    )
  })

  it('sends a page past the end to the last page', async () => {
    setToken('abc')
    fetchMocker.mockResponse(JSON.stringify({ posts: [post(41)], total: 41 }))
    const router = renderApp('/posts?page=9')

    expect(await screen.findByText('Page 3 of 3')).toBeInTheDocument()
    expect(router.state.location.search).toEqual({ page: 3 })
  })

  it('clears the error when going back to a working page', async () => {
    setToken('abc')
    vi.spyOn(console, 'error').mockImplementation(() => {})
    const page1 = JSON.stringify({
      posts: Array.from({ length: 20 }, (_, i) => post(i + 1)),
      total: 45,
    })
    fetchMocker.mockResponse(page1) // any refetch of page 1
    fetchMocker.mockResponseOnce(page1) // first load
    fetchMocker.mockResponseOnce(serverError, { status: 500 }) // page 2 fails
    const user = userEvent.setup()
    const router = renderApp('/posts')

    await user.click(await screen.findByRole('button', { name: 'Next' }))
    expect(await screen.findByRole('alert')).toHaveTextContent(
      'The server encountered a problem',
    )

    router.history.back()

    expect(await screen.findByText('Page 1 of 3')).toBeInTheDocument()
    expect(screen.queryByRole('alert')).not.toBeInTheDocument()
  })

  it('opens a post from its title', async () => {
    setToken('abc')
    fetchMocker.mockResponseOnce(JSON.stringify({ posts: [post(1)], total: 1 }))
    fetchMocker.mockResponseOnce(JSON.stringify({ ...post(1), body: '# Hi' }))
    const user = userEvent.setup()
    const router = renderApp('/posts')

    await user.click(await screen.findByRole('link', { name: 'Post 1' }))

    expect(
      await screen.findByRole('heading', { name: 'Post 1' }),
    ).toBeInTheDocument()
    expect(router.state.location.pathname).toBe(`/posts/${post(1).id}`)
  })

  it('opens the create post page', async () => {
    setToken('abc')
    fetchMocker.mockResponseOnce(JSON.stringify({ posts: [], total: 0 }))
    const user = userEvent.setup()
    const router = renderApp('/posts')

    await user.click(await screen.findByRole('link', { name: 'Create post' }))

    expect(router.state.location.pathname).toBe('/posts/new')
  })
})
