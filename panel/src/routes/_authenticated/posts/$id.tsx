import { getPost } from '@/api/getPost'
import { RouterBreadcrumbLink } from '@/components/router-breadcrumb-link'
import {
  Breadcrumb,
  BreadcrumbItem,
  BreadcrumbList,
  BreadcrumbPage,
} from '@/components/ui/breadcrumb'
import { Button } from '@/components/ui/button'
import { ApiError } from '@/lib/api'
import {
  QueryErrorResetBoundary,
  useSuspenseQuery,
} from '@tanstack/react-query'
import { createFileRoute, Link } from '@tanstack/react-router'
import { Suspense } from 'react'
import { ErrorBoundary, type FallbackProps } from 'react-error-boundary'

export const Route = createFileRoute('/_authenticated/posts/$id')({
  component: RouteComponent,
})

function RouteComponent() {
  const { id } = Route.useParams()

  return (
    <QueryErrorResetBoundary>
      {({ reset }) => (
        <ErrorBoundary
          onReset={reset}
          resetKeys={[id]}
          FallbackComponent={PostError}
        >
          <Suspense fallback={<p>Loading post...</p>}>
            <PostDetail />
          </Suspense>
        </ErrorBoundary>
      )}
    </QueryErrorResetBoundary>
  )
}

function PostError({ error, resetErrorBoundary }: FallbackProps) {
  if (error instanceof ApiError && error.status === 404) {
    return (
      <div role="alert">
        <p>Post not found.</p>
        <Link to="/posts" className="underline">
          Back to blog posts
        </Link>
      </div>
    )
  }

  return (
    <div role="alert" className="flex items-center gap-3">
      <p>{error instanceof Error ? error.message : 'Something went wrong'}</p>
      <Button variant="outline" size="sm" onPress={resetErrorBoundary}>
        Try again
      </Button>
    </div>
  )
}

function PostDetail() {
  const { id } = Route.useParams()
  const { data: post } = useSuspenseQuery({
    queryKey: ['posts', 'details', id],
    queryFn: () => getPost(id),
  })

  return (
    <>
      <Breadcrumb className="mb-4">
        <BreadcrumbList>
          <BreadcrumbItem>
            <RouterBreadcrumbLink to="/posts">Blog posts</RouterBreadcrumbLink>
          </BreadcrumbItem>
          <BreadcrumbItem>
            <BreadcrumbPage>{post.slug}</BreadcrumbPage>
          </BreadcrumbItem>
        </BreadcrumbList>
      </Breadcrumb>

      <h1 className="text-3xl font-bold">{post.title}</h1>
    </>
  )
}
