import { createFileRoute, redirect, useNavigate } from '@tanstack/react-router'
import { useAuth } from '@/context/useAuth'
import { getToken } from '@/lib/token'
import { Button } from '@/components/ui/button'
import { useState } from 'react'

export const Route = createFileRoute('/')({
  beforeLoad: () => {
    if (!getToken()) {
      throw redirect({ to: '/login' })
    }
  },
  component: RouteComponent,
})

function RouteComponent() {
  const { user, signOut } = useAuth()
  const navigate = useNavigate()
  const [isSigningOut, setIsSigningOut] = useState(false)

  async function handleSignOut() {
    setIsSigningOut(true)
    await signOut()
    await navigate({ to: '/login' })
  }

  return (
    <main className="p-8">
      <h1 className="text-3xl font-bold">Admin Panel</h1>
      <p>Signed in as {user?.display_name}</p>
      <Button onPress={handleSignOut} isDisabled={isSigningOut}>
        Sign out
      </Button>
    </main>
  )
}
