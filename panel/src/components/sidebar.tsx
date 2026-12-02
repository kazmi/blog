import { Link } from '@tanstack/react-router'
import { cn } from 'cn'

const links = [{ to: '/', label: 'Dashboard' }]

type SideBarProps = {
  isOpen: boolean
  onNavigate: () => void
}

export function Sidebar({ isOpen, onNavigate }: SideBarProps) {
  return (
    <nav
      id="sidebar"
      aria-label="Main"
      className={cn(
        'w-60 shrink-0 border-r bg-card py-2',
        'fixed top-12 bottom-0 left-0 z-20 md:static',
        isOpen ? 'block' : 'hidden md:block',
      )}
    >
      <ul>
        {links.map((link) => (
          <li key={link.to}>
            <Link
              to={link.to}
              onClick={onNavigate}
              activeOptions={{ exact: true }}
              className={cn(
                'block border-l-4 border-transparent px-4 py-2 text-sm',
                'hover:bg-muted',
                'data-[status=active]:border-primary data-[status=active]:bg-muted',
                'data-[status=active]:font-bold',
              )}
            >
              {link.label}
            </Link>
          </li>
        ))}
      </ul>
    </nav>
  )
}
