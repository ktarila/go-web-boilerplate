import { useQuery } from '@tanstack/react-query'
import { Database, HardDrive, Layers, Mail, Plug, RefreshCw, type LucideIcon } from 'lucide-react'
import { api, body } from '@/api/client'
import { Button } from '@/components/ui/Button'
import { Loaded } from '@/components/ui/Loaded'
import { PageHeader } from '@/components/ui/PageHeader'
import { StatusPill } from '@/components/ui/StatusPill'
import { Tile } from '@/components/ui/Tile'

const STATE = {
  ok: { pill: 'done', label: 'Working' },
  failed: { pill: 'problem', label: 'Failed' },
  'not set up': { pill: 'neutral', label: 'Not set up' },
} as const

const ICONS: [starts: string, icon: LucideIcon][] = [
  ['Database', Database],
  ['Migrations', Layers],
  ['File', HardDrive],
  ['Email', Mail],
]

export function ConnectionsPage() {
  const checks = useQuery({
    queryKey: ['connections'],
    queryFn: () => body(api.GET('/api/v1/admin/connections')),
    staleTime: Infinity, // each check is a real one; not to be repeated without asking
  })
  return (
    <div className="flex flex-col gap-5">
      <PageHeader
        title="Connections"
        description="The services this app depends on. They are set up on the server."
        actions={
          <Button
            disabled={checks.isFetching}
            onClick={() => {
              void checks.refetch()
            }}
          >
            <RefreshCw
              className={checks.isFetching ? 'size-4 animate-spin' : 'size-4'}
              aria-hidden
            />
            Check again
          </Button>
        }
      />
      <Loaded query={checks}>
        {(list) => (
          <ul className="grid gap-4 sm:grid-cols-2 xl:grid-cols-3">
            {list.map((c) => {
              const { pill, label } = STATE[c.status]
              const icon = ICONS.find(([starts]) => c.name.startsWith(starts))?.[1] ?? Plug
              return (
                <li
                  key={c.name}
                  className="flex min-w-0 flex-col gap-4 rounded-card bg-surface p-5 "
                >
                  <div className="flex items-start justify-between gap-3">
                    <Tile
                      icon={icon}
                      {...(c.status === 'failed' && { tone: 'red' as const })}
                      size="lg"
                    />
                    <StatusPill tone={pill}>{label}</StatusPill>
                  </div>
                  <div>
                    <h2 className="text-[15px] font-semibold">{c.name}</h2>
                    <p className="mt-0.5 text-[13px] text-fg-3 wrap-anywhere">
                      {c.detail || 'Optional. This server is not set up for it.'}
                    </p>
                  </div>
                </li>
              )
            })}
          </ul>
        )}
      </Loaded>
    </div>
  )
}
