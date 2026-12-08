import { AuthProvider } from '@/context/authProvider'
import { createAppRouter } from '@/router'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { RouterProvider, createMemoryHistory } from '@tanstack/react-router'
import { render } from '@testing-library/react'

export function renderApp(path: string, { seedUser = true } = {}) {
  const router = createAppRouter(
    createMemoryHistory({ initialEntries: [path] }),
  )

  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  })
  if (seedUser) {
    queryClient.setQueryData(['me'], {
      id: '01890000-0000-7000-8000-000000000000',
      display_name: 'Author',
      email: 'author@example.com',
      created_at: '2026-01-01T00:00:00Z',
    })
  }

  render(
    <QueryClientProvider client={queryClient}>
      <AuthProvider>
        <RouterProvider router={router} />
      </AuthProvider>
    </QueryClientProvider>,
  )

  return router
}
