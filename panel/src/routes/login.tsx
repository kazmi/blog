import { Button } from '@/components/ui/button'
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from '@/components/ui/card'
import {
  Field,
  FieldGroup,
  FieldLabel,
  FieldError,
} from '@/components/ui/field'
import { Input } from '@/components/ui/input'
import { useAuth } from '@/context/useAuth'
import { safeRedirect } from '@/lib/safeRedirect'
import { getToken } from '@/lib/token'
import { loginSchema } from '@/schemas/login'
import { createFileRoute, redirect, useNavigate } from '@tanstack/react-router'
import { useActionState } from 'react'

export const Route = createFileRoute('/login')({
  validateSearch: (search: Record<string, unknown>): { redirect?: string } => ({
    redirect: typeof search.redirect === 'string' ? search.redirect : undefined,
  }),
  beforeLoad: ({ search }) => {
    if (getToken()) {
      throw redirect({ to: safeRedirect(search.redirect) })
    }
  },
  component: RouteComponent,
})

type Errors = { email?: string; password?: string; form?: string }
type State = { errors: Errors; email: string }

const initialState: State = { errors: {}, email: '' }

function RouteComponent() {
  const { signIn } = useAuth()
  const navigate = useNavigate()
  const { redirect: redirectTo } = Route.useSearch()
  const [state, formAction, isPending] = useActionState(login, initialState)

  async function login(_previous: State, formData: FormData): Promise<State> {
    const email = String(formData.get('email') ?? '')
    const result = loginSchema.safeParse(Object.fromEntries(formData))
    if (!result.success) {
      const errors: Errors = {}
      for (const issue of result.error.issues) {
        const field = issue.path[0]
        if (field === 'email' || field === 'password') {
          errors[field] ??= issue.message
        }
      }
      return { errors, email }
    }

    try {
      await signIn(result.data)
      await navigate({ to: safeRedirect(redirectTo) })
      return { errors: {}, email }
    } catch (error) {
      const message =
        error instanceof Error ? error.message : 'Something went wrong'
      return { errors: { form: message }, email }
    }
  }

  return (
    <main className="flex min-h-screen items-center justify-center p-4">
      <Card className="w-full max-w-sm">
        <CardHeader>
          <CardTitle>Sign in</CardTitle>
          <CardDescription>Use your admin account.</CardDescription>
        </CardHeader>
        <CardContent>
          <form action={formAction} noValidate>
            <FieldGroup>
              <Field data-invalid={!!state.errors.email}>
                <FieldLabel htmlFor="email">Email</FieldLabel>
                <Input
                  id="email"
                  name="email"
                  type="email"
                  autoComplete="email"
                  defaultValue={state.email}
                  aria-invalid={!!state.errors.email}
                  aria-describedby={
                    state.errors.email ? 'email-error' : undefined
                  }
                />
                <FieldError id="email-error">{state.errors.email}</FieldError>
              </Field>
              <Field data-invalid={!!state.errors.password}>
                <FieldLabel htmlFor="password">Password</FieldLabel>
                <Input
                  id="password"
                  name="password"
                  type="password"
                  autoComplete="current-password"
                  aria-invalid={!!state.errors.password}
                  aria-describedby={
                    state.errors.password ? 'password-error' : undefined
                  }
                />
                <FieldError id="password-error">
                  {state.errors.password}
                </FieldError>
              </Field>
              <FieldError>{state.errors.form}</FieldError>
              <Button type="submit" isDisabled={isPending} className="w-full">
                Sign in
              </Button>
            </FieldGroup>
          </form>
        </CardContent>
      </Card>
    </main>
  )
}
