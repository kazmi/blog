import type { CreatePostRequest } from '@/api/createPost'
import { getPost } from '@/api/getPost'
import { updatePost } from '@/api/updatePost'
import { RouterBreadcrumbLink } from '@/components/router-breadcrumb-link'
import {
  Breadcrumb,
  BreadcrumbItem,
  BreadcrumbList,
  BreadcrumbPage,
} from '@/components/ui/breadcrumb'
import { ApiError } from '@/lib/api'
import {
  QueryErrorResetBoundary,
  useMutation,
  useQueryClient,
  useSuspenseQuery,
} from '@tanstack/react-query'
import { createFileRoute, Link, useNavigate } from '@tanstack/react-router'
import { Suspense } from 'react'
import { ErrorBoundary, type FallbackProps } from 'react-error-boundary'
import { PostForm } from './-post-form'
import { Button } from '@/components/ui/button'

export const Route = createFileRoute('/_authenticated/posts/$id_/edit')({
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
          FallbackComponent={EditError}
        >
          <Suspense fallback={<p>Loading post...</p>}>
            <EditPost />
          </Suspense>
        </ErrorBoundary>
      )}
    </QueryErrorResetBoundary>
  )
}

function EditError({ error, resetErrorBoundary }: FallbackProps) {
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

function EditPost() {
  const { id } = Route.useParams()
  const queryClient = useQueryClient()
  const navigate = useNavigate()
  const { data: post } = useSuspenseQuery({
    queryKey: ['posts', 'details', id],
    queryFn: () => getPost(id),
  })
  const mutation = useMutation({
    mutationFn: (input: CreatePostRequest) => updatePost(id, input),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: ['posts'] })
      await navigate({ to: '/posts/$id', params: { id } })
    },
  })

  return (
    <>
      <Breadcrumb className="mb-4">
        <BreadcrumbList>
          <BreadcrumbItem>
            <RouterBreadcrumbLink to="/posts">Blog posts</RouterBreadcrumbLink>
          </BreadcrumbItem>
          <BreadcrumbItem>
            <RouterBreadcrumbLink to="/posts/$id" params={{ id }}>
              {post.slug}
            </RouterBreadcrumbLink>
          </BreadcrumbItem>
          <BreadcrumbItem>
            <BreadcrumbPage>Edit</BreadcrumbPage>
          </BreadcrumbItem>
        </BreadcrumbList>
      </Breadcrumb>

      <h1 className="text-2xl font-bold">Edit post</h1>
      <p className="mt-1 mb-6 text-xs text-muted-foreground">
        Changing the title also changes the slug.
      </p>

      <PostForm
        defaultValues={{
          title: post.title,
          body: post.body,
          tags: post.tags.join(', '),
          visibility: post.published_at ? 'published' : 'draft',
        }}
        submitLabel="Save changes"
        onSubmit={mutation.mutateAsync}
      />
    </>
  )
}
