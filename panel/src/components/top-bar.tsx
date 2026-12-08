import { useAuth } from '@/context/useAuth'
import { useNavigate } from '@tanstack/react-router'
import { useState } from 'react'
import { Button } from '@/components/ui/button'
import { ListIcon } from '@phosphor-icons/react'
import { getMe } from '@/api/getMe'
import { useQuery, useQueryClient } from '@tanstack/react-query'

type TopBarProps = {
  isMenuOpen: boolean
  onMenuPress: () => void
}

export function TopBar({ isMenuOpen, onMenuPress }: TopBarProps) {
  const { signOut } = useAuth()
  const { data: user } = useQuery({
    queryKey: ['me'],
    queryFn: getMe,
    staleTime: Infinity,
  })
  const queryClient = useQueryClient()
  const navigate = useNavigate()
  const [isSigningOut, setIsSigningOut] = useState(false)

  async function handleSignOut() {
    setIsSigningOut(true)
    await signOut()
    await navigate({ to: '/login' })
    queryClient.clear()
  }

  return (
    <header className="flex h-12 items-center justify-between bg-topbar px-4 text-topbar-foreground">
      <div className="flex items-center gap-2">
        <Button
          variant="ghost"
          size="icon-sm"
          className="md:hidden"
          aria-label="Menu"
          aria-expanded={isMenuOpen}
          aria-controls="sidebar"
          onPress={onMenuPress}
        >
          <ListIcon />
        </Button>
        <span className="font-heading text-sm font-bold">Blog admin</span>
      </div>
      <div className="flex items-center gap-3 text-sm">
        <span>Signed in as {user?.display_name}</span>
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
