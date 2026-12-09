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
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { ApiError } from '@/lib/api'
import { ArrowLeftIcon, FileTextIcon, InfoIcon } from '@phosphor-icons/react'
import { PencilSimpleIcon } from '@phosphor-icons/react'
import {
  QueryErrorResetBoundary,
  useSuspenseQuery,
} from '@tanstack/react-query'
import { createFileRoute, Link } from '@tanstack/react-router'
import { Suspense } from 'react'
import { ErrorBoundary, type FallbackProps } from 'react-error-boundary'
import Markdown from 'react-markdown'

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

        <RouterLinkButton
          to="/posts/$id/edit"
          params={{ id: post.id }}
          variant="outline"
          size="sm"
        >
          <PencilSimpleIcon />
          Edit post
        </RouterLinkButton>
      </div>

      <Card role="region" aria-labelledby="general-details" className="mt-6">
        <CardHeader className="border-b">
          <CardTitle id="general-details" className="flex items-center gap-2">
            <InfoIcon aria-hidden="true" />
            General details
          </CardTitle>
        </CardHeader>
        <CardContent>
          <dl className="grid gap-6 sm:grid-cols-2 lg:grid-cols-3">
            <div>
              <dt className="text-xs font-medium text-muted-foreground uppercase">
                Slug
              </dt>
              <dd className="mt-1 font-mono break-all">/{post.slug}</dd>
            </div>

            <div>
              <dt className="text-xs font-medium text-muted-foreground uppercase">
                Status
              </dt>
              <dd className="mt-1">
                <PostStatus publishedAt={post.published_at} />
              </dd>
            </div>

            <div>
              <dt className="text-xs font-medium text-muted-foreground uppercase">
                Tags
              </dt>
              <dd className="mt-1 flex flex-wrap gap-1">
                {post.tags.length === 0
                  ? '—'
                  : post.tags.map((tag) => (
                      <span
                        key={tag}
                        className="rounded-sm border px-1.5 py-0.5"
                      >
                        {tag}
                      </span>
                    ))}
              </dd>
            </div>
          </dl>
        </CardContent>
      </Card>

      <Card role="region" aria-labelledby="markdown" className="mt-6">
        <CardHeader className="border-b">
          <CardTitle id="markdown" className="flex items-center gap-2">
            <FileTextIcon aria-hidden="true" />
            Markdown source & preview
          </CardTitle>
        </CardHeader>
        <CardContent>
          <Tabs className="flex-col">
            <TabsList aria-label="Body view">
              <TabsTrigger id="preview">Preview</TabsTrigger>
              <TabsTrigger id="source">Source</TabsTrigger>
            </TabsList>
            <TabsContent id="preview">
              <div className="prose prose-sm max-w-none dark:prose-invert">
                <Markdown>{post.body}</Markdown>
              </div>
            </TabsContent>
            <TabsContent id="source">
              <pre className="overflow-x-auto font-mono whitespace-pre-wrap">
                {post.body}
              </pre>
            </TabsContent>
          </Tabs>
        </CardContent>
      </Card>
    </>
  )
}
