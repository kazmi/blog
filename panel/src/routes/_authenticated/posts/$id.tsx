import { getPost } from '@/api/getPost'
import { PostStatus } from '@/components/post-status'
import { RouterBreadcrumbLink } from '@/components/router-breadcrumb-link'
import { RouterLinkButton } from '@/components/router-link-button'
import {
  Breadcrumb,
  BreadcrumbItem,
  BreadcrumbList,
  BreadcrumbPage,
} from '@/components/ui/breadcrumb'
import { Button } from '@/components/ui/button'
import { ApiError } from '@/lib/api'
import { ArrowLeftIcon } from '@phosphor-icons/react'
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

      <div className="flex items-start gap-3 border-b pb-4">
        <RouterLinkButton
          to="/posts"
          variant="outline"
          size="icon-sm"
          className="mt-1"
          aria-label="Back to the blog posts"
        >
          <ArrowLeftIcon />
        </RouterLinkButton>

        <div className="min-w-0 flex-1">
          <div className="flex items-center gap-3">
            <h1 className="min-w-0 text-2xl font-bold">{post.title}</h1>
            <PostStatus publishedAt={post.published_at} />
          </div>
          <p className="mt-1 text-xs text-muted-foreground">
            ID: <span className="font-mono break-all">{post.id}</span>
          </p>
        </div>
      </div>
    </>
  )
}
