import { createPost } from '@/api/createPost'
import { ApiError } from '@/lib/api'
import { zodResolver } from '@hookform/resolvers/zod'
import { postFormSchema, type PostFormValues } from '@/schemas/posts'
import { useMutation, useQueryClient } from '@tanstack/react-query'
import { createFileRoute, useNavigate } from '@tanstack/react-router'
import { useForm, useWatch } from 'react-hook-form'
import {
  Field,
  FieldGroup,
  FieldLabel,
  FieldError,
  FieldDescription,
} from '@/components/ui/field'
import { Input } from '@/components/ui/input'
import { Button } from '@/components/ui/button'
import {
  Breadcrumb,
  BreadcrumbItem,
  BreadcrumbList,
  BreadcrumbPage,
} from '@/components/ui/breadcrumb'
import { RouterBreadcrumbLink } from '@/components/router-breadcrumb-link'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'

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

  const {
    register,
    handleSubmit,
    setError,
    control,
    formState: { errors, isSubmitting },
  } = useForm<PostFormValues>({
    resolver: zodResolver(postFormSchema),
    defaultValues: { title: '', body: '', tags: '', visibility: 'draft' },
  })

  const title = useWatch({ control, name: 'title' })

  async function submit(values: PostFormValues) {
    try {
      await mutation.mutateAsync({
        title: values.title,
        body: values.body,
        tags: values.tags
          .split(',')
          .map((tag) => tag.trim())
          .filter((tag) => tag !== ''),
        published: values.visibility === 'published',
      })
    } catch (error) {
      if (!(error instanceof ApiError)) {
        setError('root', { message: 'Something went wrong' })
        return
      }
      // 409: a post with this title already exists
      if (error.status === 409) {
        setError('title', { message: error.message })
        return
      }
      // 422: one error per field, with pointers like "#/title"
      for (const fieldError of error.problem?.errors ?? []) {
        const field = fieldError.pointer.replace('#/', '')
        if (field === 'title' || field === 'body' || field === 'tags') {
          setError(field, { message: fieldError.detail })
        } else {
          setError('root', { message: fieldError.detail })
        }
      }
      if (!error.problem?.errors) {
        setError('root', { message: error.message })
      }
    }
  }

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

      <form
        onSubmit={handleSubmit(submit)}
        noValidate
        className="flex max-w-3xl flex-col gap-4"
      >
        <Card>
          <CardHeader className="border-b">
            <CardTitle>Post details</CardTitle>
          </CardHeader>
          <CardContent>
            <FieldGroup>
              <Field data-invalid={!!errors.title}>
                <FieldLabel htmlFor="title">Title</FieldLabel>
                <Input
                  id="title"
                  aria-invalid={!!errors.title}
                  aria-describedby="title-help"
                  {...register('title')}
                />

                <div className="flex justify-between gap-2">
                  {errors.title ? (
                    <FieldError id="title-help">
                      {errors.title?.message}
                    </FieldError>
                  ) : (
                    <FieldDescription id="title-help">
                      Up to 200 characters.
                    </FieldDescription>
                  )}
                  <span className="shrink-0 text-xs text-muted-foreground">
                    {[...title].length} / 200
                  </span>
                </div>
              </Field>

              <div>
                <p className="text-xs font-medium">Slug</p>
                <p className="text-xs text-muted-foreground">
                  Generated from the title when you save.
                </p>
              </div>
            </FieldGroup>
          </CardContent>
        </Card>

        <Card>
          <CardHeader className="border-b">
            <CardTitle>Content</CardTitle>
          </CardHeader>
          <CardContent>
            <Field data-invalid={!!errors.body}>
              <FieldLabel htmlFor="body" className="sr-only">
                Body
              </FieldLabel>
              <textarea
                id="body"
                rows={16}
                className="w-full rounded-none border border-input bg-transparent px-2.5 py-1 font-mono text-xs aria-invalid:border-destructive"
                aria-invalid={!!errors.body}
                aria-describedby="body-help"
                {...register('body')}
              />
              {errors.body ? (
                <FieldError id="body-help">{errors.body?.message}</FieldError>
              ) : (
                <FieldDescription id="body-help">
                  Markdown is supported.
                </FieldDescription>
              )}
            </Field>
          </CardContent>
        </Card>

        <Card>
          <CardHeader className="border-b">
            <CardTitle>
              Tags{' '}
              <span className="font-normal text-muted-foreground">
                - optional
              </span>
            </CardTitle>
          </CardHeader>
          <CardContent>
            <Field data-invalid={!!errors.tags}>
              <FieldLabel htmlFor="tags" className="sr-only">
                Tags
              </FieldLabel>
              <Input
                id="tags"
                placeholder="go, sql"
                aria-invalid={!!errors.tags}
                aria-describedby="tags-help"
                {...register('tags')}
              />
              {errors.tags ? (
                <FieldError id="tags-help">{errors.tags.message}</FieldError>
              ) : (
                <FieldDescription id="tags-help">
                  Separate tags with commas. Up to 10 tags, each up to 30
                  characters. Saved in lowercase.
                </FieldDescription>
              )}
            </Field>
          </CardContent>
        </Card>

        <Card>
          <CardHeader className="border-b">
            <CardTitle>Visibility</CardTitle>
          </CardHeader>
          <CardContent>
            <fieldset className="flex flex-col gap-3">
              <legend className="sr-only">Visibility</legend>
              <label className="flex items-start gap-2">
                <input
                  type="radio"
                  value="draft"
                  className="mt-0.5"
                  {...register('visibility')}
                />
                <span>
                  <span className="font-medium">Draft</span>
                  <span className="block text-muted-foreground">
                    Only visible in the console.
                  </span>
                </span>
              </label>
              <label className="flex items-start gap-2">
                <input
                  type="radio"
                  value="published"
                  className="mt-0.5"
                  {...register('visibility')}
                />
                <span>
                  <span className="font-medium">Published</span>
                  <span className="block text-muted-foreground">
                    Visible on the blog from the moment you save.
                  </span>
                </span>
              </label>
            </fieldset>
          </CardContent>
        </Card>

        <FieldGroup>
          <FieldError>{errors.root?.message}</FieldError>

          <Button
            type="submit"
            isDisabled={isSubmitting}
            className="self-start"
          >
            Create post
          </Button>
        </FieldGroup>
      </form>
    </>
  )
}
