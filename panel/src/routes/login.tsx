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
import { loginSchema } from '@/schemas/login'
import { createFileRoute } from '@tanstack/react-router'
import { useActionState } from 'react'

export const Route = createFileRoute('/login')({
  component: RouteComponent,
})

type Errors = { email?: string; password?: string }
type State = { errors: Errors; email: string }

const initialState: State = { errors: {}, email: '' }

function login(_previous: State, formData: FormData): State {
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

  return { errors: {}, email }
}

function RouteComponent() {
  const [state, formAction, isPending] = useActionState(login, initialState)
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
                />
                <FieldError>{state.errors.email}</FieldError>
              </Field>
              <Field data-invalid={!!state.errors.password}>
                <FieldLabel htmlFor="password">Password</FieldLabel>
                <Input
                  id="password"
                  name="password"
                  type="password"
                  autoComplete="current-password"
                  aria-invalid={!!state.errors.password}
                />
                <FieldError>{state.errors.password}</FieldError>
              </Field>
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
