import { createFileRoute } from '@tanstack/react-router'

export const Route = createFileRoute('/')({
  component: RouteComponent,
})

function RouteComponent() {
  return (
    <main className="p-8">
      <h1 className="text-3xl font-bold">Admin Panel</h1>
    </main>
  )
}
