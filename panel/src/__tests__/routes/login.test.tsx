import { describe, expect, it, vi } from 'vitest'
import { screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { fetchMocker } from '@/test/fetchMocker'
import { renderApp } from '@/test/renderApp'
import { getToken } from '@/lib/token'

describe('login', () => {
  it('asks for an email and a password when both are empty', async () => {
    const user = userEvent.setup()
    renderApp('/login')

    await user.click(await screen.findByRole('button', { name: 'Sign in' }))

    expect(await screen.findByText('Enter your email')).toBeInTheDocument()
    expect(screen.getByText('Enter your password')).toBeInTheDocument()
  })

  it('rejects an invalid email and keeps what was typed', async () => {
    const user = userEvent.setup()
    renderApp('/login')

    await user.type(await screen.findByLabelText('Email'), 'not-an-email')
    await user.type(screen.getByLabelText('Password'), 'secret')
    await user.click(screen.getByRole('button', { name: 'Sign in' }))

    expect(await screen.findByText('Enter a valid email')).toBeInTheDocument()
    expect(screen.getByLabelText('Email')).toHaveValue('not-an-email')
    expect(screen.queryByText('Enter your password')).not.toBeInTheDocument()
  })

  it('signs in and shows the blog posts page', async () => {
    fetchMocker.mockResponseOnce(
      JSON.stringify({ token: 'abc', expires_in: 900 }),
    )
    fetchMocker.mockResponse((request: Request) =>
      request.url.endsWith('/v1/me')
        ? JSON.stringify({
            id: '0190a3c4-7b2e-7c3d-8a1f-5e6d7c8b9a0f',
            display_name: 'Sam',
            email: 'sam@example.com',
            created_at: '2026-01-01T00:00:00Z',
          })
        : JSON.stringify({ posts: [], total: 0 }),
    )
    const user = userEvent.setup()
    renderApp('/login', { seedUser: false })

    await user.type(await screen.findByLabelText('Email'), 'sam@example.com')
    await user.type(screen.getByLabelText('Password'), 'secret')
    await user.click(screen.getByRole('button', { name: 'Sign in' }))

    expect(await screen.findByText('Signed in as Sam')).toBeInTheDocument()
    expect(
      await screen.findByRole('heading', { name: 'Blog posts' }),
    ).toBeInTheDocument()

    const [, init] = fetchMocker.mock.calls[0]
    expect(JSON.parse(String(init?.body))).toMatchObject({
      turnstile_token: 'test-token',
    })
  })

  it('shows the API message when the credentials are wrong', async () => {
    fetchMocker.mockResponseOnce(
      JSON.stringify({
        type: 'about:blank',
        title: 'Unauthorized',
        status: 401,
        detail: 'Invalid email or password',
      }),
      { status: 401 },
    )
    const user = userEvent.setup()
    renderApp('/login')

    await user.type(await screen.findByLabelText('Email'), 'sam@example.com')
    await user.type(screen.getByLabelText('Password'), 'wrong')
    await user.click(screen.getByRole('button', { name: 'Sign in' }))

    expect(
      await screen.findByText('Invalid email or password'),
    ).toBeInTheDocument()
  })

  it('renders a fresh widget after a failed sign-in', async () => {
    const render = vi.spyOn(window.turnstile!, 'render')
    fetchMocker.mockResponseOnce(
      JSON.stringify({
        type: 'about:blank',
        title: 'Unauthorized',
        status: 401,
        detail: 'Invalid email or password',
      }),
      { status: 401 },
    )
    const user = userEvent.setup()
    renderApp('/login')

    await user.type(await screen.findByLabelText('Email'), 'sam@example.com')
    await user.type(screen.getByLabelText('Password'), 'wrong')
    await user.click(screen.getByRole('button', { name: 'Sign in' }))

    expect(
      await screen.findByText('Invalid email or password'),
    ).toBeInTheDocument()
    expect(render).toHaveBeenCalledTimes(2)
  })

  it('asks to complete the security check when there is no token', async () => {
    vi.spyOn(window.turnstile!, 'render').mockReturnValue('widget-1') // renders no input
    const user = userEvent.setup()
    renderApp('/login')

    await user.type(await screen.findByLabelText('Email'), 'sam@example.com')
    await user.type(screen.getByLabelText('Password'), 'secret')
    await user.click(screen.getByRole('button', { name: 'Sign in' }))

    expect(
      await screen.findByText('Complete the security check'),
    ).toBeInTheDocument()
    expect(fetchMocker).not.toHaveBeenCalled()
  })

  it('stays signed out when loading the user fails after login', async () => {
    fetchMocker.mockResponseOnce(
      JSON.stringify({ token: 'abc', expires_in: 900 }),
    )
    fetchMocker.mockResponseOnce(
      JSON.stringify({
        type: 'about:blank',
        title: 'Internal Server Error',
        status: 500,
        detail: 'The server encountered a problem',
      }),
      { status: 500 },
    )
    const user = userEvent.setup()
    renderApp('/login')

    await user.type(await screen.findByLabelText('Email'), 'sam@example.com')
    await user.type(screen.getByLabelText('Password'), 'secret')
    await user.click(screen.getByRole('button', { name: 'Sign in' }))

    expect(
      await screen.findByText('The server encountered a problem'),
    ).toBeInTheDocument()
    expect(getToken()).toBeNull()
  })
})
