import { createFileRoute } from '@tanstack/react-router'
import { useAuth } from '@/context/useAuth'

export const Route = createFileRoute('/_authenticated/')({
  component: RouteComponent,
})

function RouteComponent() {
  const { user } = useAuth()
  return (
    <main className="p-8">
      <h1 className="text-3xl font-bold">Dashboard</h1>
      <p>Signed in as {user?.display_name}</p>
    </main>
  )
}
