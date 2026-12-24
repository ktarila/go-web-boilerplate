import type { ReactNode } from 'react'
import {
  CircleDot,
  KeyRound,
  LogIn,
  Mail,
  PenLine,
  Pencil,
  Play,
  Plus,
  RotateCcw,
  ShieldCheck,
  SlidersHorizontal,
  ToggleRight,
  Trash2,
  UserRound,
  VenetianMask,
  type LucideIcon,
} from 'lucide-react'
import { Link } from 'react-router'
import type { Schema } from '@/api/client'
import { Avatar } from '@/components/ui/Avatar'
import { RoleBadge } from '@/components/ui/RoleBadge'
import { Tile } from '@/components/ui/Tile'
import { cn } from '@/lib/cn'
import { useSubjects } from './subjects'
import { type Change } from './changes'

type Entry = Schema['Entry']

const ICONS: Record<string, LucideIcon> = {
  created: Plus,
  changed: Pencil,
  deleted: Trash2,
  'signed in': LogIn,
  'started impersonating': VenetianMask,
  'stopped impersonating': VenetianMask,
  'sent a password link': KeyRound,
  'made a password link': KeyRound,
  retried: RotateCcw,
  started: Play,
}

export function ActionTile({ action, className }: { action: string; className?: string }) {
  return (
    <Tile
      icon={ICONS[action] ?? CircleDot}
      size="sm"
      {...(action === 'deleted' && { tone: 'red' as const })}
      {...(className && { className })}
    />
  )
}

const capital = (text: string): string => text.charAt(0).toUpperCase() + text.slice(1)

const noted = (changes: unknown, name: string): string => {
  const value = (changes as Record<string, unknown> | null)?.[name]
  return typeof value === 'string' ? value : ''
}

/** Said of a list, which is noted beside it. */
export const ASKED = 'asked for a spreadsheet of'

/** What an entry says happened, as a sentence. */
export function Sentence({ entry: e }: { entry: Entry }) {
  const subjects = useSubjects()
  const did = capital(e.action)
  if (e.action === ASKED) {
    const list = noted(e.changes, 'list')
    return <>{list ? `${did} the ${list}` : 'Asked for a spreadsheet'}</>
  }
  if (e.action === 'signed in') {
    const how = noted(e.changes, 'with')
    return <>{how ? `${did} with ${how}` : did}</>
  }
  const who = (
    <Link
      to={`/admin/users/${e.subjectId}`}
      className="font-semibold hover:text-accent-text hover:underline"
    >
      {e.subjectName || e.subjectId}
    </Link>
  )
  if (e.action.endsWith('impersonating')) {
    return (
      <>
        {did} {who}
      </>
    )
  }
  if (e.action.endsWith('password link')) {
    return (
      <>
        {did} for {who}
      </>
    )
  }
  const thing = (subjects[e.subject] ?? e.subject).toLowerCase()
  return (
    <>
      {did} {thing}{' '}
      {e.subject === 'users'
        ? who
        : e.subject === 'settings' && (
            <code className="rounded-field bg-sunken px-1.5 py-0.5 text-xs">{e.subjectId}</code>
          )}
    </>
  )
}

const FIELDS: Record<string, [label: string, icon: LucideIcon]> = {
  name: ['Name', UserRound],
  email: ['Email', Mail],
  roles: ['Roles', ShieldCheck],
  active: ['State', ToggleRight],
  'password hash': ['Password', KeyRound],
  value: ['Value', SlidersHorizontal],
}

const value = (name: string, text: string): ReactNode => {
  if (text === 'nothing') return <span className="text-fg-3 italic">None</span>
  if (name === 'active') return text === 'yes' ? 'Active' : 'Deactivated'
  if (name === 'roles') {
    return (
      <span className="flex flex-wrap gap-1">
        {text.split(', ').map((role) => (
          <RoleBadge key={role} role={role} />
        ))}
      </span>
    )
  }
  return text
}

/** What an entry opens to show: what is new, or what was there before and is now. */
export function Changes({ entry, changes }: { entry: Entry; changes: Change[] }) {
  const person = entry.subject === 'users' && entry.action === 'created'
  const named = person ? changes.find((c) => c.name === 'name')?.after : undefined
  const rest = named
    ? changes.filter((c) => !['name', 'email'].includes(c.name) && c.after !== 'nothing')
    : changes
  return (
    <div className="animate-rise overflow-hidden rounded-card border border-line bg-surface ">
      {named && (
        <div className="flex items-center gap-3 border-b border-line bg-raised px-4 py-3">
          <Avatar name={named} className="size-10" />
          <div className="min-w-0">
            <p className="font-display font-semibold">{named}</p>
            <p className="text-[13px] text-fg-3 wrap-anywhere">
              {changes.find((c) => c.name === 'email')?.after}
            </p>
          </div>
        </div>
      )}
      <ul className="grid gap-x-6 gap-y-4 p-4 sm:grid-cols-2 xl:grid-cols-3">
        {rest.map((c) => (
          <Field key={c.name} change={c} isNew={entry.action === 'created'} />
        ))}
      </ul>
    </div>
  )
}

function Field({ change: { name, before, after }, isNew }: { change: Change; isNew: boolean }) {
  const [label, icon] = FIELDS[name] ?? [capital(name), PenLine]
  const was = before !== null && before !== 'hidden' && !isNew
  return (
    <li className={cn('flex min-w-0 items-start gap-3', was && 'sm:col-span-full')}>
      <Tile icon={icon} />
      <div className="min-w-0 flex-1">
        <p className="text-xs text-fg-3">{label}</p>
        {was ? (
          <div className="mt-1 grid gap-2 sm:grid-cols-2">
            <Side label="Before" className="border-danger bg-danger-soft text-danger-text">
              {value(name, before)}
            </Side>
            <Side label="Now" className="border-ok bg-ok-soft text-ok-text">
              {value(name, after)}
            </Side>
          </div>
        ) : (
          <div className="font-medium wrap-anywhere">
            {before === 'hidden' ? (isNew ? 'Set' : 'Changed') : value(name, after)}
          </div>
        )}
      </div>
    </li>
  )
}

function Side({
  label,
  className,
  children,
}: {
  label: string
  className: string
  children: ReactNode
}) {
  return (
    <div className={cn('min-w-0 rounded-r-field border-l-3 px-3 py-2 wrap-anywhere', className)}>
      <p className="text-xs font-semibold">{label}</p>
      <div className="mt-0.5 font-medium">{children}</div>
    </div>
  )
}
