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

function problem(status: number, detail: string, errors?: object[]) {
  return JSON.stringify({
    type: 'about:blank',
    title: detail,
    status,
    detail,
    errors,
  })
}

async function fillIn(user: ReturnType<typeof userEvent.setup>) {
  await user.type(await screen.findByLabelText('Title'), 'Hello, world')
  await user.type(screen.getByLabelText('Body'), '# Hello')
}

describe('create post page', () => {
  it('creates a post and opens it', async () => {
    setToken('abc')
    fetchMocker.mockResponseOnce(JSON.stringify(post), { status: 201 }) // POST
    fetchMocker.mockResponseOnce(JSON.stringify(post)) // GET the new post
    const user = userEvent.setup()
    const router = renderApp('/posts/new')

    await user.type(await screen.findByLabelText('Title'), 'Hello, world')
    await user.type(screen.getByLabelText('Body'), '# Hello')
    await user.type(screen.getByLabelText('Tags'), 'go, sql')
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

  it('shows what is missing without sending anything', async () => {
    setToken('abc')
    const user = userEvent.setup()
    renderApp('/posts/new')

    await user.click(await screen.findByRole('button', { name: 'Create post' }))

    expect(await screen.findByText('Enter a title')).toBeInTheDocument()
    expect(screen.getByLabelText('Title')).toHaveAccessibleDescription(
      'Enter a title',
    )
    expect(screen.getByLabelText('Body')).toHaveAccessibleDescription(
      'Write the post',
    )
    expect(fetchMocker).not.toHaveBeenCalled()
  })

  it('shows a duplicate title under Title', async () => {
    setToken('abc')
    fetchMocker.mockResponseOnce(
      problem(409, 'A post with this title already exists'),
      { status: 409 },
    )
    const user = userEvent.setup()
    renderApp('/posts/new')

    await fillIn(user)
    await user.click(screen.getByRole('button', { name: 'Create post' }))

    expect(await screen.findByLabelText('Title')).toHaveAccessibleDescription(
      'A post with this title already exists',
    )
  })

  it('shows API field errors under their fields', async () => {
    setToken('abc')
    fetchMocker.mockResponseOnce(
      problem(422, 'Validation errors', [
        { pointer: '#/tags', detail: 'must not contain duplicates' },
      ]),
      { status: 422 },
    )
    const user = userEvent.setup()
    renderApp('/posts/new')

    await fillIn(user)
    await user.type(screen.getByLabelText('Tags'), 'go, go')
    await user.click(screen.getByRole('button', { name: 'Create post' }))

    expect(
      await screen.findByText('must not contain duplicates'),
    ).toBeInTheDocument()
  })

  it('shows other errors and keeps what was typed', async () => {
    setToken('abc')
    fetchMocker.mockResponseOnce(
      problem(500, 'The server encountered a problem'),
      {
        status: 500,
      },
    )
    const user = userEvent.setup()
    renderApp('/posts/new')

    await fillIn(user)
    await user.click(screen.getByRole('button', { name: 'Create post' }))

    expect(
      await screen.findByText('The server encountered a problem'),
    ).toBeInTheDocument()
    expect(screen.getByLabelText('Title')).toHaveValue('Hello, world')
  })

  it('publishes the post when Published is chosen', async () => {
    setToken('abc')
    fetchMocker.mockResponseOnce(JSON.stringify(post), { status: 201 })
    fetchMocker.mockResponseOnce(JSON.stringify(post))
    const user = userEvent.setup()
    renderApp('/posts/new')

    await fillIn(user)
    await user.click(screen.getByRole('radio', { name: /Published/ }))
    await user.click(screen.getByRole('button', { name: 'Create post' }))

    await screen.findByRole('heading', { name: 'Hello, world' })
    const [, init] = fetchMocker.mock.calls[0]
    expect(JSON.parse(String(init?.body))).toMatchObject({ published: true })
  })
})
