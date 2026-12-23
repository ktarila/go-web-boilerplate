import { Suspense, useEffect, useRef, useState } from 'react'
import { Ellipsis, Search, X } from 'lucide-react'
import { NavLink, Outlet, useLocation } from 'react-router'
import { useMe } from '@/auth/me'
import { Loading } from '@/components/ui/Loading'
import { AccountMenu, ImpersonationBanner } from '@/features/account/AccountMenu'
import { Notifications } from '@/features/notifications/Notifications'
import { GlobalSearch } from '@/features/search/GlobalSearch'
import { cn } from '@/lib/cn'
import { Brand } from './Brand'
import { sections } from './menu'
import { Sidebar } from './Sidebar'
import { SkipLink } from './SkipLink'
import { ThemeChoice } from './ThemeChoice'

/**
 * What every page inside the app shares: the sidebar on a computer, the bar
 * along the bottom on a phone, and the page.
 */
export function Workspace() {
  const [open, setOpen] = useState<'menu' | 'search' | null>(null)
  const close = () => {
    setOpen(null)
  }
  const search = () => {
    setOpen('search')
  }
  useEffect(() => {
    const key = (e: KeyboardEvent) => {
      if (!(e.ctrlKey || e.metaKey) || e.key.toLowerCase() !== 'k') return
      e.preventDefault() // the browser's own use of it
      // Not over a question that is waiting for an answer.
      setOpen((now) => (now === null && document.querySelector('dialog[open]') ? now : 'search'))
    }
    document.addEventListener('keydown', key)
    return () => {
      document.removeEventListener('keydown', key)
    }
  }, [])
  return (
    <div className="flex min-h-screen flex-col bg-page lg:pl-60">
      <SkipLink />
      <aside className="fixed inset-y-0 left-0 z-30 hidden w-60 flex-col bg-panel text-on-panel lg:flex">
        <div className="flex h-14 shrink-0 items-center px-5">
          <Brand to="/app" />
        </div>
        <Sidebar />
      </aside>
      <header className="sticky top-0 z-20 flex h-14 shrink-0 items-center gap-1 bg-surface px-3 sm:px-6">
        <div className="lg:hidden">
          <Brand to="/app" compact />
        </div>
        <button
          type="button"
          onClick={search}
          className="hidden h-9 w-80 max-w-full items-center gap-2.5 rounded-field bg-sunken px-3 text-fg-2 transition-colors hover:bg-line hover:text-fg lg:flex"
        >
          <Search className="size-4" aria-hidden />
          <span className="flex-1 text-left">Search</span>
          <kbd className="font-sans text-xs font-medium">Ctrl K</kbd>
        </button>
        <span className="flex-1" />
        <button
          type="button"
          aria-label="Search"
          onClick={search}
          className="flex size-11 shrink-0 items-center justify-center rounded-field text-fg-2 transition-colors hover:bg-sunken hover:text-fg lg:hidden"
        >
          <Search className="size-5" aria-hidden />
        </button>
        <Notifications />
        <AccountMenu />
      </header>
      {open === 'menu' && <MenuSheet onClose={close} />}
      {open === 'search' && <GlobalSearch onClose={close} />}
      <ImpersonationBanner />
      <main
        id="main"
        tabIndex={-1}
        className="mx-auto w-full max-w-7xl min-w-0 flex-1 px-4 pt-6 pb-28 outline-none sm:px-6 lg:pb-10"
      >
        <Suspense fallback={<Loading />}>
          <Outlet />
        </Suspense>
      </main>
      <BottomBar
        onMenu={() => {
          setOpen('menu')
        }}
      />
    </div>
  )
}

/** On a phone: the main pages along the bottom, in reach of a thumb, and Menu for the rest. */
function BottomBar({ onMenu }: { onMenu: () => void }) {
  const { pathname } = useLocation()
  const me = useMe()
  // Only the pages this person may use, as in the menu.
  const bar = sections(me)
    .flatMap((section) => section.items)
    .filter((i) => i.bar)
  const elsewhere = !bar.some(({ to }) =>
    to === '/app' ? pathname === to : pathname.startsWith(to),
  )
  const ITEM = 'flex flex-col items-center justify-center gap-1 text-[11px]'
  return (
    <nav
      aria-label="Shortcuts"
      style={{ gridTemplateColumns: `repeat(${String(bar.length + 1)}, minmax(0, 1fr))` }}
      className="fixed inset-x-0 bottom-0 z-30 grid bg-panel pb-[env(safe-area-inset-bottom)] lg:hidden"
    >
      {bar.map(({ to, label, icon: Icon }) => (
        <NavLink
          key={to}
          to={to}
          end={to === '/app'}
          className={({ isActive }) =>
            cn(
              ITEM,
              'h-15',
              isActive ? 'bg-cobalt font-semibold text-on-cobalt' : 'font-medium text-panel-muted',
            )
          }
        >
          <Icon className="size-5.5" strokeWidth={1.9} aria-hidden />
          {label}
        </NavLink>
      ))}
      <button
        type="button"
        aria-haspopup="dialog"
        onClick={onMenu}
        className={cn(
          ITEM,
          'h-15',
          elsewhere ? 'bg-cobalt font-semibold text-on-cobalt' : 'font-medium text-panel-muted',
        )}
      >
        <Ellipsis className="size-5.5" strokeWidth={1.9} aria-hidden />
        Menu
      </button>
    </nav>
  )
}

/** Every page, in a sheet that rises from the bottom. Following a link, or tapping outside, closes it. */
function MenuSheet({ onClose }: { onClose: () => void }) {
  const ref = useRef<HTMLDialogElement>(null)
  const me = useMe()
  useEffect(() => {
    const dialog = ref.current
    if (!dialog) return
    if (!dialog.open) dialog.showModal()
    const click = (e: Event) => {
      if (e.target === dialog || (e.target as Element).closest('a')) dialog.close()
    }
    dialog.addEventListener('click', click)
    return () => {
      dialog.removeEventListener('click', click)
    }
  }, [])
  const tile =
    'flex flex-col items-center justify-center gap-1.5 rounded-field bg-panel-2 px-1 py-3.5 text-center text-xs font-semibold text-on-panel'
  return (
    <dialog
      ref={ref}
      aria-label="Menu"
      onClose={onClose}
      className="mx-0 mt-auto mb-0 max-h-[85dvh] w-full max-w-none animate-rise bg-panel text-on-panel backdrop:bg-black/60"
    >
      <div className="flex items-center justify-between px-5 pt-4 pb-2">
        <p className="font-display text-lg font-semibold">Menu</p>
        <button
          type="button"
          aria-label="Close the menu"
          onClick={() => ref.current?.close()}
          className="flex size-11 items-center justify-center rounded-field bg-panel-2"
        >
          <X className="size-5" aria-hidden />
        </button>
      </div>
      <nav aria-label="Main" className="px-4 pb-[calc(env(safe-area-inset-bottom)+1.25rem)]">
        {sections(me).map(({ name, items }) => (
          <div key={name} className="mb-4">
            <p className="mb-2 px-1 text-xs font-medium text-panel-muted">{name}</p>
            <ul className="grid grid-cols-3 gap-2 sm:grid-cols-4">
              {items.map(({ to, label, icon: Icon }) => (
                <li key={to} className="contents">
                  <NavLink
                    to={to}
                    end={to === '/app'}
                    className={({ isActive }) => cn(tile, isActive && 'bg-cobalt text-on-cobalt')}
                  >
                    <Icon className="size-5.5" strokeWidth={1.9} aria-hidden />
                    {label}
                  </NavLink>
                </li>
              ))}
            </ul>
          </div>
        ))}
        <ThemeChoice />
      </nav>
    </dialog>
  )
}
