import { Sidebar } from '@/components/sidebar'
import { TopBar } from '@/components/top-bar'
import { refreshToken } from '@/lib/api'
import { getToken } from '@/lib/token'
import { createFileRoute, Outlet, redirect } from '@tanstack/react-router'
import { useState } from 'react'

export const Route = createFileRoute('/_authenticated')({
  beforeLoad: async ({ location }) => {
    if (getToken()) {
      return
    }
    try {
      await refreshToken()
    } catch {
      throw redirect({ to: '/login', search: { redirect: location.href } })
    }
  },
  component: AuthenticatedLayout,
})

function AuthenticatedLayout() {
  const [isSidebarOpen, setIsSidebarOpen] = useState(false)

  return (
    <div className="flex min-h-screen flex-col">
      <TopBar
        isMenuOpen={isSidebarOpen}
        onMenuPress={() => setIsSidebarOpen((open) => !open)}
      />
      <div className="flex flex-1">
        <Sidebar
          isOpen={isSidebarOpen}
          onNavigate={() => setIsSidebarOpen(false)}
        />
        <main className="min-w-0 flex-1 p-6">
          <Outlet />
        </main>
      </div>
    </div>
  )
}
