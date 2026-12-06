import { listPosts } from '@/api/listPosts'
import { DataTable } from '@/components/data-table'
import { Button } from '@/components/ui/button'
import {
  QueryErrorResetBoundary,
  useSuspenseQuery,
} from '@tanstack/react-query'
import { createFileRoute } from '@tanstack/react-router'
import { Suspense } from 'react'
import { ErrorBoundary } from 'react-error-boundary'
import { columns } from './-columns'

export const Route = createFileRoute('/_authenticated/posts/')({
  component: RouteComponent,
})

function RouteComponent() {
  return (
    <>
      <h1 className="mb-4 text-3xl font-bold">Blog posts</h1>

      <QueryErrorResetBoundary>
        {({ reset }) => (
          <ErrorBoundary
            onReset={reset}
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
  const { data } = useSuspenseQuery({
    queryKey: ['posts', 'list'],
    queryFn: () => listPosts({ page: 1, pageSize: 20 }),
  })

  return (
    <DataTable
      columns={columns}
      data={data.posts}
      label="Blog posts"
      rowHeader="title"
    />
  )
}
