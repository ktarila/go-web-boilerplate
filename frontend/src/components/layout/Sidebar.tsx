import { NavLink } from 'react-router'
import { useMe } from '@/auth/me'
import { cn } from '@/lib/cn'
import { sections } from './menu'
import { ThemeChoice } from './ThemeChoice'

/** The menu, and the theme. On a phone it is the Menu sheet instead. */
export function Sidebar() {
  const me = useMe()
  return (
    <>
      <nav aria-label="Main" className="min-h-0 flex-1 overflow-y-auto py-4">
        {sections(me).map(({ name, items }) => (
          <div key={name} className="mb-6">
            <p className="mb-1.5 px-5 text-xs font-medium text-panel-muted">{name}</p>
            <ul>
              {items.map(({ to, label, icon: Icon }) => (
                <li key={to}>
                  <NavLink
                    to={to}
                    end={to === '/app'}
                    className={({ isActive }) =>
                      cn(
                        // From edge to edge, so what is chosen is a solid bar.
                        'flex h-10 items-center gap-3 px-5 font-medium transition-colors focus-visible:-outline-offset-2',
                        isActive
                          ? 'bg-cobalt font-semibold text-on-cobalt'
                          : 'text-panel-muted hover:bg-panel-2 hover:text-on-panel',
                      )
                    }
                  >
                    <Icon className="size-4.5 shrink-0" strokeWidth={1.9} aria-hidden />
                    <span className="truncate">{label}</span>
                  </NavLink>
                </li>
              ))}
            </ul>
          </div>
        ))}
      </nav>
      <div className="p-4">
        <ThemeChoice />
      </div>
    </>
  )
}
