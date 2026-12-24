import type { ComponentProps } from 'react'
import type { Schema } from '@/api/client'
import { Avatar } from '@/components/ui/Avatar'
import { Table } from '@/components/ui/Table'
import { When } from '@/components/ui/When'
import { when } from '@/lib/date'
import { ActionTile, ASKED, Changes, Sentence } from './auditWords'
import { useSubjects } from './subjects'
import { changesIn, overview } from './changes'

type Entry = Schema['Entry']

const SOURCES: Record<string, string> = {
  cli: 'command line',
  job: 'background job',
  database: 'directly in the database',
}

/** Entries from the audit log, a line each, opening to show what changed. */
export function AuditTable({
  label,
  entries,
  page,
}: {
  label: string
  entries: Entry[]
  page: ComponentProps<typeof Table>['page']
}) {
  const subjects = useSubjects()
  return (
    <Table
      label={label}
      rows={entries}
      page={page}
      rowKey={(e) => e.id}
      rowName={(e) =>
        `${e.action} ${subjects[e.subject] ?? e.subject} ${e.subjectName}, ${when(e.at)}`
      }
      empty="Nothing found"
      details={(e) => {
        const changes = changesIn(e.changes)
        // One thing noted is already in the overview.
        const said = changes.length === 1 && changes[0]?.before === null
        return changes.length > 0 && !said && <Changes entry={e} changes={changes} />
      }}
      columns={[
        {
          head: 'What',
          sort: 'action',
          cell: (e) => {
            const about =
              e.action === 'signed in' || e.action === ASKED ? '' : overview(changesIn(e.changes))
            return (
              <div className="flex items-center gap-3">
                <ActionTile action={e.action} />
                <div className="min-w-0">
                  <Sentence entry={e} />
                  {about && <div className="text-[13px] text-fg-3">{about}</div>}
                </div>
              </div>
            )
          },
        },
        { head: 'Who', sort: 'who', cell: (e) => <Who entry={e} /> },
        { head: 'When', sort: 'when', cell: (e) => <When at={e.at} /> },
      ]}
    />
  )
}

function Who({ entry: { actor, impersonator, source, ip } }: { entry: Entry }) {
  const name = impersonator || actor
  const note = impersonator ? `acting as ${actor}` : SOURCES[source]
  return (
    <div className="flex items-center gap-2.5">
      <Avatar name={name} className="size-8 @max-4xl:hidden" />
      <div className="min-w-0">
        <div className="font-medium">{name}</div>
        {note && <div className="text-[13px] text-fg-3">{note}</div>}
        {ip && <div className="text-[13px] text-fg-3 tabular-nums">IP {ip}</div>}
      </div>
    </div>
  )
}
