import { describe, expect, it } from 'vitest'
import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import {
  RouterProvider,
  createMemoryHistory,
  createRouter,
} from '@tanstack/react-router'
import { routeTree } from '@/routeTree.gen'

function renderLogin() {
  const router = createRouter({
    routeTree,
    history: createMemoryHistory({ initialEntries: ['/login'] }),
  })

  render(<RouterProvider router={router} />)
}

describe('login', () => {
  it('asks for an email and a password when both are empty', async () => {
    const user = userEvent.setup()
    renderLogin()

    await user.click(await screen.findByRole('button', { name: 'Sign in' }))

    expect(await screen.findByText('Enter your email')).toBeInTheDocument()
    expect(screen.getByText('Enter your password')).toBeInTheDocument()
  })

  it('rejects an invalid email and keeps what was typed', async () => {
    const user = userEvent.setup()
    renderLogin()

    await user.type(await screen.findByLabelText('Email'), 'not-an-email')
    await user.type(screen.getByLabelText('Password'), 'secret')
    await user.click(screen.getByRole('button', { name: 'Sign in' }))

    expect(await screen.findByText('Enter a valid email')).toBeInTheDocument()
    expect(screen.getByLabelText('Email')).toHaveValue('not-an-email')
    expect(screen.queryByText('Enter your password')).not.toBeInTheDocument()
  })

  it('shows no errors for a valid email and password', async () => {
    const user = userEvent.setup()
    renderLogin()

    await user.type(await screen.findByLabelText('Email'), 'sam@example.com')
    await user.type(screen.getByLabelText('Password'), 'secret')
    await user.click(screen.getByRole('button', { name: 'Sign in' }))

    expect(screen.queryByText('Enter your email')).not.toBeInTheDocument()
    expect(screen.queryByText('Enter a valid email')).not.toBeInTheDocument()
    expect(screen.queryByText('Enter your password')).not.toBeInTheDocument()
  })
})
