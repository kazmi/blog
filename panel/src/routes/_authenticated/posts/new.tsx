import { createPost } from '@/api/createPost'
import { useMutation, useQueryClient } from '@tanstack/react-query'
import { createFileRoute, useNavigate } from '@tanstack/react-router'
import {
  Breadcrumb,
  BreadcrumbItem,
  BreadcrumbList,
  BreadcrumbPage,
} from '@/components/ui/breadcrumb'
import { RouterBreadcrumbLink } from '@/components/router-breadcrumb-link'
import { PostForm } from './-post-form'

export const Route = createFileRoute('/_authenticated/posts/new')({
  component: RouteComponent,
})

function RouteComponent() {
  const queryClient = useQueryClient()
  const navigate = useNavigate()
  const mutation = useMutation({
    mutationFn: createPost,
    onSuccess: async (post) => {
      await queryClient.invalidateQueries({ queryKey: ['posts'] })
      await navigate({ to: '/posts/$id', params: { id: post.id } })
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
            <BreadcrumbPage>Create post</BreadcrumbPage>
          </BreadcrumbItem>
        </BreadcrumbList>
      </Breadcrumb>

      <h1 className="text-2xl font-bold">Create post</h1>
      <p className="mt-1 mb-6 text-xs text-muted-foreground">
        Write a new post. You can save it as a draft and publish it later.
      </p>

      <PostForm
        defaultValues={{ title: '', body: '', tags: '', visibility: 'draft' }}
        submitLabel="Create post"
        onSubmit={mutation.mutateAsync}
      />
    </>
  )
}
