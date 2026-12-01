import { describe, expect, it, vi } from 'vitest'
import { render, screen } from '@testing-library/react'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import {
  RouterProvider,
  createMemoryHistory,
  createRouter,
} from '@tanstack/react-router'
import { routeTree } from '@/routeTree.gen'
import { fetchMocker } from '@/test/fetchMocker'

fetchMocker.enableMocks()

function renderDashboard() {
  const router = createRouter({
    routeTree,
    history: createMemoryHistory({ initialEntries: ['/'] }),
    defaultErrorComponent: ({ error }) => (
      <p>{error instanceof Error ? error.message : 'Something went wrong'}</p>
    ),
  })

  const queryClient = new QueryClient()

  render(
    <QueryClientProvider client={queryClient}>
      <RouterProvider router={router} />
    </QueryClientProvider>,
  )
}

describe('dashboard', () => {
  it('shows the error when the user is not authenticated', async () => {
    vi.spyOn(console, 'error').mockImplementation(() => {})
    vi.spyOn(console, 'warn').mockImplementation(() => {})

    fetchMocker.mockResponseOnce(
      JSON.stringify({
        type: 'about:blank',
        title: 'Unauthorized',
        status: 401,
        detail: 'You must be authenticated',
      }),
      { status: 401 },
    )

    renderDashboard()

    expect(
      await screen.findByText('You must be authenticated'),
    ).toBeInTheDocument()
  })
})
