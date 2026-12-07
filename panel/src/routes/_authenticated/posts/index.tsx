import { listPosts } from '@/api/listPosts'
import { DataTable } from '@/components/data-table'
import { Button } from '@/components/ui/button'
import {
  QueryErrorResetBoundary,
  useSuspenseQuery,
} from '@tanstack/react-query'
import { createFileRoute, Navigate } from '@tanstack/react-router'
import { Suspense } from 'react'
import { ErrorBoundary } from 'react-error-boundary'
import { columns } from './-columns'
import { postsSearchSchema } from '@/schemas/posts'
import { RouterLinkButton } from '@/components/router-link-button'

export const Route = createFileRoute('/_authenticated/posts/')({
  validateSearch: (search: Record<string, unknown>) =>
    postsSearchSchema.parse(search),
  component: RouteComponent,
})

function RouteComponent() {
  const { page, page_size } = Route.useSearch()

  return (
    <>
      <div className="mb-4 flex items-center justify-between gap-2">
        <h1 className="text-2xl font-bold">Blog posts</h1>
        <RouterLinkButton to="/posts/new" size="sm">
          Create post
        </RouterLinkButton>
      </div>

      <QueryErrorResetBoundary>
        {({ reset }) => (
          <ErrorBoundary
            onReset={reset}
            resetKeys={[page, page_size]}
            fallbackRender={({ error, resetErrorBoundary }) => (
              <div role="alert" className="flex items-center gap-3">
                <p>
                  {error instanceof Error
                    ? error.message
                    : 'Something went wrong'}
                </p>
                <Button
                  variant="outline"
                  size="sm"
                  onPress={resetErrorBoundary}
                >
                  Try again
                </Button>
              </div>
            )}
          >
            <Suspense fallback={<p>Loading posts…</p>}>
              <PostsList />
            </Suspense>
          </ErrorBoundary>
        )}
      </QueryErrorResetBoundary>
    </>
  )
}

function PostsList() {
  const { page = 1, page_size: pageSize = 20 } = Route.useSearch()
  const navigate = Route.useNavigate()

  const { data } = useSuspenseQuery({
    queryKey: ['posts', 'list', { page, pageSize }],
    queryFn: () => listPosts({ page, pageSize }),
  })

  const pageCount = Math.max(Math.ceil(data.total / pageSize), 1)
  if (page > pageCount) {
    return (
      <Navigate
        from={Route.fullPath}
        search={(prev) => ({ ...prev, page: pageCount })}
        replace
      />
    )
  }

  return (
    <DataTable
      columns={columns}
      data={data.posts}
      label="Blog posts"
      rowHeader="title"
      pagination={{ pageIndex: page - 1, pageSize }}
      rowCount={data.total}
      onPaginationChange={(next) =>
        navigate({
          search: {
            page: next.pageIndex + 1,
            page_size: postsSearchSchema.shape.page_size.parse(next.pageSize),
          },
        })
      }
    />
  )
}
