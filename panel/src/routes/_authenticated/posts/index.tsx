import { createFileRoute } from '@tanstack/react-router'

export const Route = createFileRoute('/_authenticated/posts/')({
  component: RouteComponent,
})

function RouteComponent() {
  return <h1 className="text-3xl font-bold">Blog posts</h1>
}
