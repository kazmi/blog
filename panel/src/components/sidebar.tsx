import { Link } from '@tanstack/react-router'

const links = [{ to: '/', label: 'Dashboard' }]

export function SideBar() {
  return (
    <nav aria-label="Main" className="w-60 shrink-0 border-r bg-card p-2">
      <ul>
        {links.map((link) => (
          <li key={link.to}>
            <Link
              to={link.to}
              activeOptions={{ exact: true }}
              className="block px-3 py-2 text-sm hover:bg-muted data-[status=active]:bg-muted data-[status=active]:font-bold"
            >
              {link.label}
            </Link>
          </li>
        ))}
      </ul>
    </nav>
  )
}
