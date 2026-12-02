import { describe, expect, it } from 'vitest'
import { screen } from '@testing-library/react'
import { renderApp } from '@/test/renderApp'
import userEvent from '@testing-library/user-event'
import { fetchMocker } from '@/test/fetchMocker'
import { getToken } from '@/lib/token'

describe('dashboard', () => {
  it('sends a signed-out visitor to the login page', async () => {
    renderApp('/')

    expect(
      await screen.findByRole('button', { name: 'Sign in' }),
    ).toBeInTheDocument()
  })

  it('signs out and returns to the login page', async () => {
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
    fetchMocker.mockResolvedValueOnce(new Response(null, { status: 204 }))
    const user = userEvent.setup()
    renderApp('/login')

    await user.type(await screen.findByLabelText('Email'), 'sam@example.com')
    await user.type(screen.getByLabelText('Password'), 'secret')
    await user.click(screen.getByRole('button', { name: 'Sign in' }))
    await user.click(await screen.findByRole('button', { name: 'Sign out' }))

    expect(
      await screen.findByRole('button', { name: 'Sign in' }),
    ).toBeInTheDocument()
  })

  it('signs out in the browser even when the logout request fails', async () => {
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
    await user.click(await screen.findByRole('button', { name: 'Sign out' }))

    expect(
      await screen.findByRole('button', { name: 'Sign in' }),
    ).toBeInTheDocument()
    expect(getToken()).toBeNull()
  })

  it('marks the dashboard link as the current page', async () => {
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
    const user = userEvent.setup()
    renderApp('/login')

    await user.type(await screen.findByLabelText('Email'), 'sam@example.com')
    await user.type(screen.getByLabelText('Password'), 'secret')
    await user.click(screen.getByRole('button', { name: 'Sign in' }))

    expect(
      await screen.findByRole('link', { name: 'Dashboard' }),
    ).toHaveAttribute('aria-current', 'page')
  })
})
