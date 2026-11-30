import { useQuery } from '@tanstack/react-query'
import { createFileRoute } from '@tanstack/react-router'
import { getMe } from '../api/getMe'

export const Route = createFileRoute('/')({
  component: RouteComponent,
})

function RouteComponent() {
  const { data, error, isPending } = useQuery({
    queryKey: ['me'],
    queryFn: getMe,
    retry: false,
  })

  return (
    <main className="p-8">
      <h1 className="text-3xl font-bold">Admin Panel</h1>
      {isPending && <p>Loading...</p>}
      {error && <p>{error.message}</p>}
      {data && <p>Signed in as {data.display_name}</p>}
    </main>
  )
}
