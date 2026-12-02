import { useAuth } from '@/context/useAuth'
import { useNavigate } from '@tanstack/react-router'
import { useState } from 'react'
import { Button } from '@/components/ui/button'

export function TopBar() {
  const { user, signOut } = useAuth()
  const navigate = useNavigate()
  const [isSigningOut, setIsSigningOut] = useState(false)

  async function handleSignOut() {
    setIsSigningOut(true)
    await signOut()
    await navigate({ to: '/login' })
  }

  return (
    <header className="flex h-12 items-center justify-between bg-topbar px-4 text-topbar-foreground">
      <span className="font-heading text-sm font-bold">Blog admin</span>
      <div className="flex items-center gap-3 text-sm">
        <span>{user?.display_name}</span>
        <Button
          variant="ghost"
          size="sm"
          onPress={handleSignOut}
          isDisabled={isSigningOut}
        >
          Sign out
        </Button>
      </div>
    </header>
  )
}
