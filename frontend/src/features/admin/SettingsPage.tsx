import { useState } from 'react'
import { useMutation, useQuery } from '@tanstack/react-query'
import {
  Bell,
  Building2,
  Mail,
  MessagesSquare,
  SlidersHorizontal,
  type LucideIcon,
} from 'lucide-react'
import { api, body, type Schema } from '@/api/client'
import { fieldError } from '@/api/query-client'
import { Button } from '@/components/ui/Button'
import { SwitchField, TextAreaField, TextField } from '@/components/ui/Field'
import { Loaded } from '@/components/ui/Loaded'
import { PageHeader } from '@/components/ui/PageHeader'
import { Tile } from '@/components/ui/Tile'
import { toast } from '@/components/ui/toast'
import { cn } from '@/lib/cn'

type Setting = Schema['Current']
type Value = string | number | boolean | string[]

interface Look {
  icon: LucideIcon
  about: string
}

/** How each area looks. One that is not here still shows, with a plain icon. */
const AREAS: Record<string, Look> = {
  General: { icon: Building2, about: 'What people see across the app.' },
  Email: { icon: Mail, about: 'How the app’s emails look and where replies go.' },
  Notifications: { icon: Bell, about: 'Whether people are emailed as well as told in the app.' },
  Tickets: { icon: MessagesSquare, about: 'How the support desk works.' },
}

const OTHER: Look = { icon: SlidersHorizontal, about: '' }

/** Draws itself from the list the server sends, so a new setting needs nothing here. */
export function SettingsPage() {
  const settings = useQuery({
    queryKey: ['settings'],
    queryFn: () => body(api.GET('/api/v1/admin/settings')),
  })
  return (
    <div className="flex flex-col gap-4">
      <PageHeader title="Settings" description="Changes take effect at once, for everyone." />
      <Loaded query={settings}>
        {(list) => <Tabs areas={[...new Set(list.map((s) => s.area))]} list={list} />}
      </Loaded>
    </div>
  )
}

/** One tab for each area. Only the chosen one is drawn. */
function Tabs({ areas, list }: { areas: string[]; list: Setting[] }) {
  const [chosen, choose] = useState(areas[0])
  const current = areas.includes(chosen ?? '') ? chosen : areas[0]
  const inArea = list.filter((s) => s.area === current)
  return (
    <div className="grid items-start gap-5 lg:grid-cols-[15rem_minmax(0,1fr)]">
      <div
        role="tablist"
        aria-label="Settings"
        aria-orientation="vertical"
        className="flex max-w-full gap-1 overflow-x-auto rounded-card bg-surface p-1.5 lg:sticky lg:top-18 lg:flex-col lg:overflow-visible"
      >
        {areas.map((n) => {
          const TabIcon = (AREAS[n] ?? OTHER).icon
          return (
            <button
              key={n}
              type="button"
              role="tab"
              id={`tab-${n}`}
              aria-selected={n === current}
              aria-controls="settings-panel"
              onClick={() => {
                choose(n)
              }}
              className={cn(
                'flex h-10 shrink-0 items-center gap-2 rounded-field px-4 text-left text-sm whitespace-nowrap transition-colors lg:w-full',
                n === current
                  ? 'bg-ink font-semibold text-on-ink'
                  : 'font-medium text-fg-2 hover:bg-sunken hover:text-fg',
              )}
            >
              <TabIcon className="size-4" aria-hidden />
              {n}
            </button>
          )
        })}
      </div>
      <div role="tabpanel" id="settings-panel" aria-labelledby={`tab-${current ?? ''}`}>
        {/* Drawn anew when anyone saves, so nobody edits what is no longer so. */}
        <Area
          key={(current ?? '') + JSON.stringify(inArea.map((s) => s.value))}
          name={current ?? ''}
          settings={inArea}
        />
      </div>
    </div>
  )
}

function Area({ name, settings }: { name: string; settings: Setting[] }) {
  const [edits, setEdits] = useState<Record<string, Value>>({})
  const dirty = Object.keys(edits).length > 0
  const { icon, about } = AREAS[name] ?? OTHER
  const save = useMutation({
    mutationFn: (changes: Record<string, Value | null>) =>
      body(api.PUT('/api/v1/admin/settings', { body: changes })),
    onSuccess: () => {
      toast('Saved.')
    },
  })
  return (
    <section className="flex flex-col gap-4">
      <div className="flex items-center gap-3">
        <Tile icon={icon} size="lg" />
        <div className="min-w-0">
          <h2 className="text-[15px] font-semibold">{name}</h2>
          <p className="text-[13px] text-fg-3">{about}</p>
        </div>
      </div>
      <form
        noValidate
        className="min-w-0 overflow-hidden rounded-card bg-surface "
        onSubmit={(e) => {
          e.preventDefault()
          save.mutate(edits)
        }}
      >
        {settings.map((s) => (
          <div key={s.key} className="flex flex-col items-start gap-1.5 border-b border-line p-5">
            <Edit
              setting={s}
              value={edits[s.key] ?? (s.value as Value)}
              error={fieldError(save.error, s.key)}
              onChange={(value) => {
                setEdits({ ...edits, [s.key]: value })
              }}
            />
            {s.changed && (
              <button
                type="button"
                className="text-xs font-semibold text-accent-text hover:underline"
                onClick={() => {
                  save.mutate({ [s.key]: null })
                }}
              >
                Reset to default{s.default !== '' && `: ${shown(s.default as Value)}`}
              </button>
            )}
          </div>
        ))}
        <div className="flex items-center justify-end gap-4 bg-raised px-5 py-3">
          {dirty && <span className="text-[13px] text-fg-3">You have changes to save</span>}
          <Button type="submit" disabled={!dirty || save.isPending}>
            Save
          </Button>
        </div>
      </form>
    </section>
  )
}

const shown = (value: Value): string =>
  typeof value === 'boolean'
    ? value
      ? 'on'
      : 'off'
    : Array.isArray(value)
      ? value.join(', ')
      : String(value)

function Edit({
  setting: { kind, label, help, min, max },
  value,
  error,
  onChange,
}: {
  setting: Setting
  value: Value
  error: string | undefined
  onChange: (value: Value) => void
}) {
  const hint = help || undefined
  if (kind === 'bool') {
    return (
      <SwitchField
        label={label}
        hint={hint}
        error={error}
        checked={value === true}
        onChange={(e) => {
          onChange(e.target.checked)
        }}
      />
    )
  }
  if (kind === 'list') {
    return (
      <TextAreaField
        label={label}
        hint={hint ?? 'One on each line'}
        error={error}
        value={(value as string[]).join('\n')}
        onChange={(e) => {
          onChange(e.target.value.split('\n'))
        }}
      />
    )
  }
  return (
    <div className="w-full">
      <TextField
        label={label}
        hint={hint}
        error={error}
        type={kind === 'int' ? 'number' : kind}
        value={String(value)}
        {...(kind === 'int' ? { min, max } : { maxLength: max })}
        onChange={(e) => {
          onChange(kind === 'int' ? Number(e.target.value) : e.target.value)
        }}
      />
    </div>
  )
}
