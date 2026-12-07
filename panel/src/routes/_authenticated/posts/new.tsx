import { createPost } from '@/api/createPost'
import { ApiError } from '@/lib/api'
import { zodResolver } from '@hookform/resolvers/zod'
import { postFormSchema, type PostFormValues } from '@/schemas/posts'
import { useMutation, useQueryClient } from '@tanstack/react-query'
import { createFileRoute, useNavigate } from '@tanstack/react-router'
import { useForm } from 'react-hook-form'
import {
  Field,
  FieldGroup,
  FieldLabel,
  FieldError,
} from '@/components/ui/field'
import { Input } from '@/components/ui/input'
import { Button } from '@/components/ui/button'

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
    formState: { errors, isSubmitting },
  } = useForm<PostFormValues>({
    resolver: zodResolver(postFormSchema),
    defaultValues: { title: '', body: '', tags: '', visibility: 'draft' },
  })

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
      <h1 className="mb-4 text-3xl font-bold">New post</h1>

      <form onSubmit={handleSubmit(submit)} noValidate className="max-w-2xl">
        <FieldGroup>
          <Field data-invalid={!!errors.title}>
            <FieldLabel htmlFor="title">Title</FieldLabel>
            <Input
              id="title"
              aria-invalid={!!errors.title}
              aria-describedby={errors.title ? 'title-error' : undefined}
              {...register('title')}
            />
            <FieldError id="title-error">{errors.title?.message}</FieldError>
          </Field>

          <Field data-invalid={!!errors.body}>
            <FieldLabel htmlFor="body">Body (Markdown)</FieldLabel>
            <textarea
              id="body"
              rows={16}
              className="w-full rounded-none border border-input bg-transparent px-2.5 py-1 font-mono text-xs aria-invalid:border-destructive"
              aria-invalid={!!errors.body}
              aria-describedby={errors.body ? 'body-error' : undefined}
              {...register('body')}
            />
            <FieldError id="body-error">{errors.body?.message}</FieldError>
          </Field>

          <Field data-invalid={!!errors.tags}>
            <FieldLabel htmlFor="tags">Tags (comma separated)</FieldLabel>
            <Input
              id="tags"
              placeholder="go, postgres"
              aria-invalid={!!errors.tags}
              aria-describedby={errors.tags ? 'tags-error' : undefined}
              {...register('tags')}
            />
            <FieldError id="tags-error">{errors.tags?.message}</FieldError>
          </Field>

          <fieldset className="flex flex-col gap-3">
            <legend className="mb-2 text-xs font-medium">Visibility</legend>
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
