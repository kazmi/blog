import { z } from 'zod'

export const loginSchema = z.object({
  email: z
    .string()
    .min(1, 'Enter your email')
    .pipe(z.email('Enter a valid email')),
  password: z.string().min(1, 'Enter your password'),
  turnstile_token: z
    .string('Complete the security check')
    .min(1, 'Complete the security check'),
})

export type LoginRequest = z.infer<typeof loginSchema>
