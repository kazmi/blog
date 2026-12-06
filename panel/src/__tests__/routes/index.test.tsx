import { describe, expect, it } from 'vitest'
import { screen } from '@testing-library/react'
import { renderApp } from '@/test/renderApp'
import userEvent from '@testing-library/user-event'
import { fetchMocker } from '@/test/fetchMocker'
import { getToken } from '@/lib/token'

async function signIn() {
  fetchMocker.mockResponseOnce(
    JSON.stringify({ token: 'abc', expires_in: 900 }),
  )
  fetchMocker.mockResponseOnce(
    JSON.stringify({
      id: '0190a3c4-7b2e-7c3d-8a1f-5e6d7c8b9a0f',
      display_name: 'Sam',
      email: 'sam@example.com',
      created_at: '2026-01-01T00:00:00Z',
    }),
  )
  fetchMocker.mockResponseOnce(JSON.stringify({ posts: [], total: 0 }))
  const user = userEvent.setup()
  renderApp('/login')

  await user.type(await screen.findByLabelText('Email'), 'sam@example.com')
  await user.type(screen.getByLabelText('Password'), 'secret')
  await user.click(screen.getByRole('button', { name: 'Sign in' }))

  return user
}

describe('app shell', () => {
  it('sends a signed-out visitor to the login page', async () => {
    renderApp('/')

    expect(
      await screen.findByRole('button', { name: 'Sign in' }),
    ).toBeInTheDocument()
  })

  it('sends a signed-in user from / to the blog posts page', async () => {
    await signIn()

    expect(
      await screen.findByRole('heading', { name: 'Blog posts' }),
    ).toBeInTheDocument()
  })

  it('signs out and returns to the login page', async () => {
    const user = await signIn()
    fetchMocker.mockResolvedValueOnce(new Response(null, { status: 204 }))

    await user.click(await screen.findByRole('button', { name: 'Sign out' }))

    expect(
      await screen.findByRole('button', { name: 'Sign in' }),
    ).toBeInTheDocument()
  })

  it('signs out in the browser even when the logout request fails', async () => {
    const user = await signIn()
    fetchMocker.mockResponseOnce(
      JSON.stringify({
        type: 'about:blank',
        title: 'Internal Server Error',
        status: 500,
        detail: 'The server encountered a problem',
      }),
      { status: 500 },
    )

    await user.click(await screen.findByRole('button', { name: 'Sign out' }))

    expect(
      await screen.findByRole('button', { name: 'Sign in' }),
    ).toBeInTheDocument()
    expect(getToken()).toBeNull()
  })

  it('marks the blog posts link as the current page', async () => {
    await signIn()

    expect(
      await screen.findByRole('link', { name: 'Blog posts' }),
    ).toHaveAttribute('aria-current', 'page')
  })

  it('toggles the menu button', async () => {
    const user = await signIn()
    const menu = await screen.findByRole('button', { name: 'Menu' })

    expect(menu).toHaveAttribute('aria-expanded', 'false')
    await user.click(menu)
    expect(menu).toHaveAttribute('aria-expanded', 'true')
  })

  it('remembers the requested page when sending a visitor to the login page', async () => {
    const router = renderApp('/?tab=1')

    await screen.findByRole('button', { name: 'Sign in' })

    expect(router.state.location.search).toEqual({ redirect: '/?tab=1' })
  })
})
