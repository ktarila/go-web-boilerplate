import { keepPreviousData, useQuery } from '@tanstack/react-query'
import { Link } from 'react-router'
import { api, body } from '@/api/client'
import { ListCard } from '@/components/ui/Card'
import { ExportButton, Exports } from '@/components/ui/Exports'
import { SelectField, TextField } from '@/components/ui/Field'
import { Loaded } from '@/components/ui/Loaded'
import { PageHeader } from '@/components/ui/PageHeader'
import { SearchField } from '@/components/ui/SearchField'
import { given, useFilters } from '@/components/ui/filters'
import { AuditTable } from './AuditTable'
import { SUBJECTS } from './changes'

export function AuditPage() {
  const { get, set, page, size, sort } = useFilters()
  const [search, subject, subjectId, from, to] = [
    get('search'),
    get('subject'),
    get('subjectId'),
    get('from'),
    get('to'),
  ]
  const log = useQuery({
    queryKey: ['audit_log', search, subject, subjectId, from, to, page, size, sort],
    queryFn: () =>
      body(
        api.GET('/api/v1/admin/audit', {
          params: {
            query: given({
              search,
              subject,
              subjectId,
              from,
              to,
              page,
              size,
              sort: sort as 'when',
            }),
          },
        }),
      ),
    placeholderData: keepPreviousData,
  })
  return (
    <div className="flex flex-col gap-4">
      <PageHeader
        title="Audit log"
        description="Who did what, and when. It cannot be changed or deleted."
        actions={
          <ExportButton kind="audit-log" filters={{ search, subject, subjectId, from, to }} />
        }
      />
      <Exports kind="audit-log" />
      <ListCard
        filters={
          <>
            <SearchField label="Search" placeholder="A name, an IP address, or what was done" />
            <div className="w-44 max-sm:w-full">
              <SelectField
                labelAt="hidden"
                label="About"
                value={subject}
                onChange={(value) => {
                  set('subject', value)
                }}
                options={[
                  { value: '', label: 'About anything' },
                  ...Object.entries(SUBJECTS).map(([name, label]) => ({
                    value: name,
                    label: `${label}s`,
                  })),
                ]}
              />
            </div>
            <TextField
              labelAt="beside"
              label="From"
              type="date"
              value={from}
              onChange={(e) => {
                set('from', e.target.value)
              }}
            />
            <TextField
              labelAt="beside"
              label="To"
              type="date"
              value={to}
              onChange={(e) => {
                set('to', e.target.value)
              }}
            />
          </>
        }
      >
        {subjectId && (
          <p className="border-b border-line px-4 py-2.5">
            Showing one record.{' '}
            <Link to="/admin/audit" className="font-semibold underline">
              Show everything
            </Link>
          </p>
        )}
        <Loaded query={log}>
          {(list) => (
            <>
              <AuditTable label="Audit log" entries={list.items} page={list} />
            </>
          )}
        </Loaded>
      </ListCard>
    </div>
  )
}
