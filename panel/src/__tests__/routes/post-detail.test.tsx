import { describe, expect, it, vi } from 'vitest'
import { screen, within } from '@testing-library/react'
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
  tags: ['go'],
  published_at: null,
  created_at: '2026-12-05T08:10:48Z',
  updated_at: '2026-12-05T10:03:19Z',
}

function problem(status: number, title: string) {
  return JSON.stringify({ type: 'about:blank', title, status, detail: title })
}

describe('post detail page', () => {
  it('shows the post', async () => {
    setToken('abc')
    fetchMocker.mockResponseOnce(JSON.stringify(post))
    renderApp(`/posts/${post.id}`)

    expect(
      await screen.findByRole('heading', { name: 'Hello, world' }),
    ).toBeInTheDocument()

    const breadcrumb = screen.getByRole('navigation', { name: 'breadcrumb' })
    expect(
      within(breadcrumb).getByRole('link', { name: 'Blog posts' }),
    ).toHaveAttribute('href', '/posts')
    expect(within(breadcrumb).getByText('hello-world')).toBeInTheDocument()

    expect(
      screen.getByRole('link', { name: 'Back to the blog posts' }),
    ).toHaveAttribute('href', '/posts')
    expect(screen.getByRole('link', { name: 'Edit post' })).toHaveAttribute(
      'href',
      `/posts/${post.id}/edit`,
    )
    expect(screen.getAllByText('Draft')).toHaveLength(2)
    expect(screen.getByText(post.id)).toBeInTheDocument()

    const details = screen.getByRole('region', { name: 'General details' })
    expect(within(details).getByText('/hello-world')).toBeInTheDocument()
    expect(within(details).getByText('go')).toBeInTheDocument()
  })

  it('shows "Post not found" and links back to the list', async () => {
    setToken('abc')
    vi.spyOn(console, 'error').mockImplementation(() => {})
    fetchMocker.mockResponseOnce(problem(404, 'Not Found'), { status: 404 })
    fetchMocker.mockResponseOnce(JSON.stringify({ posts: [], total: 0 }))
    const user = userEvent.setup()
    const router = renderApp(`/posts/${post.id}`)

    expect(await screen.findByRole('alert')).toHaveTextContent(
      'Post not found.',
    )

    await user.click(screen.getByRole('link', { name: 'Back to blog posts' }))
    expect(router.state.location.pathname).toBe('/posts')
  })

  it('shows other errors with Try again', async () => {
    setToken('abc')
    vi.spyOn(console, 'error').mockImplementation(() => {})
    fetchMocker.mockResponseOnce(problem(500, 'Internal Server Error'), {
      status: 500,
    })
    renderApp(`/posts/${post.id}`)

    expect(await screen.findByRole('alert')).toHaveTextContent(
      'Internal Server Error',
    )
    expect(
      screen.getByRole('button', { name: 'Try again' }),
    ).toBeInTheDocument()
  })

  it('shows the Markdown source', async () => {
    setToken('abc')
    fetchMocker.mockResponseOnce(JSON.stringify(post))
    const user = userEvent.setup()
    renderApp(`/posts/${post.id}`)

    await user.click(await screen.findByRole('tab', { name: 'Source' }))

    expect(screen.getByRole('tabpanel')).toHaveTextContent('# Hello')
  })

  it('renders the Markdown preview', async () => {
    setToken('abc')
    fetchMocker.mockResponseOnce(
      JSON.stringify({ ...post, body: '# Hello\n\n<b>bold</b> text' }),
    )
    renderApp(`/posts/${post.id}`)

    const preview = await screen.findByRole('tabpanel')
    expect(
      within(preview).getByRole('heading', { name: 'Hello' }),
    ).toBeInTheDocument()
    expect(within(preview).queryByText('bold')).not.toBeInTheDocument()
  })
})
