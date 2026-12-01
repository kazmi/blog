import { createFileRoute, redirect } from '@tanstack/react-router'
import { useAuth } from '@/context/useAuth'
import { getToken } from '@/lib/token'

export const Route = createFileRoute('/')({
  beforeLoad: () => {
    if (!getToken()) {
      throw redirect({ to: '/login' })
    }
  },
  component: RouteComponent,
})

function RouteComponent() {
  const { user } = useAuth()

  return (
    <main className="p-8">
      <h1 className="text-3xl font-bold">Admin Panel</h1>
      <p>Signed in as {user?.display_name}</p>
    </main>
  )
}
