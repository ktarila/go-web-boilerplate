import { useEffect, useRef, useState } from 'react'
import { Autocomplete } from '@base-ui/react/autocomplete'
import { keepPreviousData, useQuery } from '@tanstack/react-query'
import { Moon, Search, Settings, UserPlus, UserRound, type LucideIcon } from 'lucide-react'
import { useNavigate } from 'react-router'
import { api, body } from '@/api/client'
import { useCan } from '@/auth/can'
import { useMe } from '@/auth/me'
import { sections } from '@/components/layout/menu'
import { Tile } from '@/components/ui/Tile'
import { useSettled } from '@/components/ui/filters'
import { toggleTheme } from '@/lib/theme'

interface Found {
  id: string
  label: string
  detail?: string
  icon: LucideIcon
  go: () => void
}

/**
 * Finds anything in the app: pages, people, settings. Each kind of record adds
 * a group here as it arrives.
 */
export function GlobalSearch({ onClose }: { onClose: () => void }) {
  const ref = useRef<HTMLDialogElement>(null)
  const [text, setText] = useState('')
  const typed = text.trim().toLowerCase()
  const asked = useSettled(typed)
  const me = useMe()
  const findsPeople = useCan('listUsers')
  const findsSettings = useCan('listSettings')
  const addsUsers = useCan('addUser')
  const navigate = useNavigate()
  useEffect(() => {
    const dialog = ref.current
    if (!dialog) return
    if (!dialog.open) dialog.showModal()
    const click = (e: Event) => {
      if (e.target === dialog) dialog.close()
    }
    dialog.addEventListener('click', click)
    return () => {
      dialog.removeEventListener('click', click)
    }
  }, [])

  const people = useQuery({
    queryKey: ['users', 'search', asked],
    queryFn: () =>
      body(api.GET('/api/v1/admin/users', { params: { query: { search: asked, size: 10 } } })),
    enabled: findsPeople && asked !== '',
    placeholderData: keepPreviousData,
  })
  const settings = useQuery({
    queryKey: ['settings'],
    queryFn: () => body(api.GET('/api/v1/admin/settings')),
    enabled: findsSettings && asked !== '',
  })

  const open = (to: string) => () => {
    void navigate(to)
  }
  const has = (...words: string[]) => words.join(' ').toLowerCase().includes(typed)
  const pages = [
    ...sections(me).flatMap(({ items }) => items),
    { to: '/app/account', label: 'My account', icon: UserRound },
  ].map(({ to, label, icon }): Found => ({ id: to, label, icon, go: open(to) }))
  const actions: Found[] = [
    ...(addsUsers
      ? [
          {
            id: 'add',
            label: 'Add a user',
            icon: UserPlus,
            go: open('/admin/users/add'),
          },
        ]
      : []),
    {
      id: 'theme',
      label: 'Switch between light and dark',
      icon: Moon,
      go: toggleTheme,
    },
  ]
  const groups = [
    { name: 'Pages', items: pages.filter((p) => has(p.label)) },
    { name: 'Actions', items: actions.filter((a) => has(a.label)) },
    {
      name: 'People',
      items: (typed ? (people.data?.items ?? []) : [])
        .filter((u) => has(u.name, u.email))
        .map((u): Found => ({
          id: u.id,
          label: u.name,
          detail: u.email,
          icon: UserRound,
          go: open(`/admin/users/${u.id}`),
        })),
    },
    {
      name: 'Settings',
      items: (typed ? (settings.data ?? []) : [])
        .filter((s) => has(s.label, s.area))
        .map((s): Found => ({
          id: s.key,
          label: s.label,
          detail: s.area,
          icon: Settings,
          go: open('/admin/settings'),
        })),
    },
  ].filter((g) => g.items.length > 0)
  const waiting = findsPeople && typed !== '' && (asked !== typed || people.isFetching)

  return (
    <dialog
      ref={ref}
      aria-label="Search"
      onClose={onClose}
      className="mx-auto mt-[12vh] mb-auto w-full max-w-xl overflow-hidden animate-rise rounded-block bg-surface text-fg backdrop:bg-black/60 max-sm:mt-4 max-sm:max-w-[calc(100vw-2rem)]"
    >
      <Autocomplete.Root
        inline
        open
        mode="none"
        autoHighlight="always"
        items={groups}
        value={text}
        onValueChange={setText}
        itemToStringValue={(item: Found) => item.label}
      >
        <div className="relative border-b border-line">
          <Search
            className="pointer-events-none absolute top-1/2 left-4 size-4.5 -translate-y-1/2 text-fg-3"
            aria-hidden
          />
          <Autocomplete.Input
            aria-label="Search everything"
            placeholder={
              findsPeople && findsSettings ? 'Search pages, people and settings' : 'Search'
            }
            className="h-13 w-full bg-transparent pr-4 pl-11 text-base outline-none placeholder:text-fg-3"
          />
        </div>
        <Autocomplete.Empty className="text-fg-3 not-empty:px-4 not-empty:py-8 not-empty:text-center">
          {waiting ? 'Searching…' : `Nothing found for “${text}”`}
        </Autocomplete.Empty>
        <Autocomplete.List className="max-h-[min(24rem,60vh)] overflow-y-auto not-empty:p-2">
          {(group: (typeof groups)[number]) => (
            <Autocomplete.Group key={group.name} items={group.items} className="mb-2 last:mb-0">
              <Autocomplete.GroupLabel className="px-2.5 py-1.5 text-xs font-medium text-fg-3">
                {group.name}
              </Autocomplete.GroupLabel>
              <Autocomplete.Collection>
                {(item: Found) => (
                  <Autocomplete.Item
                    key={item.id}
                    value={item}
                    onClick={() => {
                      item.go()
                      ref.current?.close()
                    }}
                    className="flex min-h-11 cursor-pointer items-center gap-3 rounded-field px-2.5 outline-none data-highlighted:bg-sunken sm:min-h-10"
                  >
                    <Tile icon={item.icon} size="sm" />
                    <span className="truncate font-medium">{item.label}</span>
                    {item.detail && (
                      <span className="ml-auto truncate text-[13px] text-fg-3">{item.detail}</span>
                    )}
                  </Autocomplete.Item>
                )}
              </Autocomplete.Collection>
            </Autocomplete.Group>
          )}
        </Autocomplete.List>
      </Autocomplete.Root>
      <p className="border-t border-line px-4 py-2 text-xs text-fg-3 max-sm:hidden">
        ↑ ↓ to move, Enter to open, Esc to close
      </p>
    </dialog>
  )
}
