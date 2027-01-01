import { useEffect, useRef } from 'react'
import { useMutation, useQuery } from '@tanstack/react-query'
import { Download, FileSpreadsheet, LoaderCircle, TriangleAlert } from 'lucide-react'
import { api, body, type Schema } from '@/api/client'
import { useCan } from '@/auth/can'
import { download } from '@/lib/download'
import { when } from '@/lib/date'
import { count } from '@/lib/number'
import { Button } from './Button'
import { Card } from './Card'
import { forExport } from './filters'
import { toast } from './toast'

type Export = Schema['Export']

/** The lists that can be exported, and what each is called in a sentence. The server's are in internal/app. */
const LISTS = {
  tickets: 'tickets',
  users: 'users',
  'audit-log': 'audit log',
} as const

export type List = keyof typeof LISTS

/**
 * Asks for a spreadsheet of a list as it is filtered. It is made in the
 * background; `Exports` on the same page shows it. `query` is what the page
 * asked for its list with.
 */
export function ExportButton({ kind, query }: { kind: List; query: Record<string, unknown> }) {
  const may = useCan('askExport')
  const ask = useMutation({
    mutationFn: () =>
      body(api.POST('/api/v1/exports', { body: { kind, filters: forExport(query) } })),
    onSuccess: () => {
      toast('Making the spreadsheet. You can leave this page; you will be told when it is ready.')
    },
  })
  if (!may) return null
  return (
    <Button
      variant="outline"
      disabled={ask.isPending}
      onClick={() => {
        ask.mutate()
      }}
    >
      <FileSpreadsheet className="size-4 text-fg-3" aria-hidden />
      Export to Excel
    </Button>
  )
}

/**
 * A list's spreadsheets being made, and those ready to download. The server
 * tells the page as each moves on, so nothing here polls.
 */
export function Exports({ kind }: { kind: List }) {
  const may = useCan('askExport')
  const list = useQuery({
    enabled: may,
    queryKey: ['exports', kind],
    queryFn: () => body(api.GET('/api/v1/exports', { params: { query: { kind } } })),
  })
  // Tell the person when one that was being made is done, wherever they are on this page.
  const waiting = useRef<Set<string> | null>(null)
  useEffect(() => {
    if (!list.data) return
    const now = new Set(list.data.filter((x) => !finished(x)).map((x) => x.id))
    for (const id of waiting.current ?? []) {
      const x = list.data.find((e) => e.id === id)
      if (x?.ready) toast(`Your spreadsheet of the ${LISTS[kind]} is ready to download.`)
      if (x?.status === 'failed') toast('The spreadsheet could not be made.', 'error')
    }
    waiting.current = now
  }, [list.data, kind])
  const shown = (list.data ?? []).filter((x) => !x.fileName || x.ready || !finished(x) || x.error)
  if (shown.length === 0) return null
  return (
    <Card
      icon={FileSpreadsheet}
      title="Spreadsheets"
      description="Made in the background, so the app stays quick. A finished one can be downloaded for an hour."
    >
      <ul
        aria-label="Spreadsheets"
        aria-live="polite"
        className="flex flex-col divide-y divide-line"
      >
        {shown.map((x) => (
          <li key={x.id} className="py-3 first:pt-0 last:pb-0">
            <Row x={x} />
          </li>
        ))}
      </ul>
    </Card>
  )
}

/** Done, one way or the other. */
const finished = (x: Export): boolean => x.status === 'succeeded' || x.status === 'failed'

function Row({ x }: { x: Export }) {
  if (x.status === 'failed')
    return (
      <p className="flex items-center gap-3 text-danger-text">
        <TriangleAlert className="size-4 shrink-0" aria-hidden />
        <span className="min-w-0 flex-1">
          The spreadsheet asked for {when(x.createdAt)} could not be made.
          {x.error && <span className="block text-[13px] text-fg-3">{x.error}</span>}
        </span>
      </p>
    )
  if (!finished(x)) {
    const percent = x.total > 0 ? Math.min(100, Math.round((x.progress / x.total) * 100)) : 0
    return (
      <div className="flex flex-col gap-2">
        <p className="flex items-center gap-3">
          <LoaderCircle className="size-4 shrink-0 animate-spin text-accent-text" aria-hidden />
          <span className="min-w-0 flex-1 font-medium">
            {x.status === 'queued' ? 'Waiting to start' : 'Making the spreadsheet'}
            <span className="font-normal text-fg-3"> · asked for {when(x.createdAt)}</span>
          </span>
          {x.total > 0 && (
            <span className="text-[13px] text-fg-3 tabular-nums">
              {count(x.progress)} of {count(x.total)} rows
            </span>
          )}
        </p>
        <div
          role="progressbar"
          aria-label="Rows written"
          aria-valuemin={0}
          aria-valuemax={100}
          aria-valuenow={percent}
          className="h-1.5 overflow-hidden rounded-field bg-sunken"
        >
          <div
            className="h-full rounded-field bg-accent transition-[width]"
            style={{ width: `${String(percent)}%` }}
          />
        </div>
      </div>
    )
  }
  return (
    <div className="flex flex-wrap items-center gap-3">
      <FileSpreadsheet className="size-4 shrink-0 text-fg-3" aria-hidden />
      <span className="min-w-0 flex-[1_1_12rem]">
        <span className="block font-medium wrap-anywhere">{x.fileName}</span>
        <span className="text-[13px] text-fg-3">
          {count(x.rows)} rows
          {x.expiresAt && ` · the link works until ${when(x.expiresAt)}`}
        </span>
      </span>
      <Button
        onClick={() => {
          void download(`/api/v1/exports/${x.id}/file`, x.fileName)
        }}
      >
        <Download className="size-4" aria-hidden />
        Download
      </Button>
    </div>
  )
}
