import { createFileRoute } from '@tanstack/react-router'

export const Route = createFileRoute('/login')({
  component: RouteComponent,
})

function RouteComponent() {
  return (
    <main className="p-8">
      <h1 className="text-3xl font-bold">Login Page</h1>
    </main>
  )
}
