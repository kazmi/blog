import { createRouter, type RouterHistory } from '@tanstack/react-router'
import { routeTree } from '@/routeTree.gen'

export function createAppRouter(history?: RouterHistory) {
  return createRouter({
    routeTree,
    history,
    defaultPendingComponent: () => <p className="p-8">Loading...</p>,
    defaultErrorComponent: ({ error }) => (
      <p className="p-8">
        {error instanceof Error ? error.message : 'Something went wrong'}
      </p>
    ),
  })
}

export type AppRouter = ReturnType<typeof createAppRouter>

declare module '@tanstack/react-router' {
  interface Register {
    router: AppRouter
  }
}
