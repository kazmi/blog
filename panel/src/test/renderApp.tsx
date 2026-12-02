import { AuthProvider } from '@/context/authProvider'
import { createAppRouter } from '@/router'
import { RouterProvider, createMemoryHistory } from '@tanstack/react-router'
import { render } from '@testing-library/react'

export function renderApp(path: string) {
  const router = createAppRouter(
    createMemoryHistory({ initialEntries: [path] }),
  )

  render(
    <AuthProvider>
      <RouterProvider router={router} />
    </AuthProvider>,
  )

  return router
}
