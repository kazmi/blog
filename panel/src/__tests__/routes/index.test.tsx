import { describe, expect, it } from 'vitest'
import { screen } from '@testing-library/react'
import { renderApp } from '@/test/renderApp'

describe('dashboard', () => {
  it('sends a signed-out visitor to the login page', async () => {
    renderApp('/')

    expect(
      await screen.findByRole('button', { name: 'Sign in' }),
    ).toBeInTheDocument()
  })
})
