import { keepPreviousData, useMutation, useQuery } from '@tanstack/react-query'
import { Cog, RotateCcw } from 'lucide-react'
import { api, body, type Schema } from '@/api/client'
import { Action } from '@/components/ui/Action'
import { Button } from '@/components/ui/Button'
import { ListCard } from '@/components/ui/Card'
import { SelectField } from '@/components/ui/Field'
import { Loaded } from '@/components/ui/Loaded'
import { PageHeader } from '@/components/ui/PageHeader'
import { Tile } from '@/components/ui/Tile'
import { Segments } from '@/components/ui/Segments'
import { When } from '@/components/ui/When'
import { SearchField } from '@/components/ui/SearchField'
import { StatusPill } from '@/components/ui/StatusPill'
import { Table } from '@/components/ui/Table'
import { toast } from '@/components/ui/toast'
import { given, useFilters } from '@/components/ui/filters'

type Job = Schema['Job']

export function JobsPage() {
  const { get, set, page, size, sort } = useFilters()
  const [search, kind, status] = [get('search'), get('kind'), get('status')]
  const kinds = useQuery({
    queryKey: ['job-kinds'],
    queryFn: () => body(api.GET('/api/v1/admin/jobs/kinds')),
    staleTime: Infinity,
  })
  const jobs = useQuery({
    queryKey: ['jobs', search, kind, status, page, size, sort],
    queryFn: () =>
      body(
        api.GET('/api/v1/admin/jobs', {
          params: {
            query: given({
              search,
              kind,
              status: status as Job['status'],
              page,
              size,
              sort: sort as 'kind',
            }),
          },
        }),
      ),
    placeholderData: keepPreviousData,
  })
  const start = useMutation({
    mutationFn: (name: string) => api.POST('/api/v1/admin/jobs', { body: { kind: name } }),
    onSuccess: () => {
      toast('Started. It will appear at the top of the list.')
    },
  })
  const retry = useMutation({
    mutationFn: (id: string) =>
      api.POST('/api/v1/admin/jobs/{id}/retry', { params: { path: { id } } }),
    onSuccess: () => {
      toast('Trying again.')
    },
  })
  const selected = kinds.data?.find((k) => k.name === kind)
  return (
    <div className="flex flex-col gap-4">
      <PageHeader
        title="Jobs"
        description="Work done in the background. One that fails is tried five times, then waits here."
        actions={
          selected?.nightly && (
            <Button
              disabled={start.isPending}
              onClick={() => {
                start.mutate(selected.name)
              }}
            >
              Run “{selected.label}” now
            </Button>
          )
        }
      />
      <ListCard
        filters={
          <>
            <SearchField label="Search" placeholder="Search" />
            <div className="w-56 max-sm:w-full">
              <SelectField
                labelAt="hidden"
                label="Kind"
                value={kind}
                onChange={(value) => {
                  set('kind', value)
                }}
                options={[
                  { value: '', label: 'Any kind' },
                  ...(kinds.data?.map(({ name, label }) => ({ value: name, label: label })) ?? []),
                ]}
              />
            </div>
            <Segments
              label="Status"
              value={status}
              onChange={(value) => {
                set('status', value)
              }}
              options={[
                { value: '', label: 'All' },
                ...Object.entries(STATUS).map(([name, [, label]]) => ({
                  value: name,
                  label: label,
                })),
              ]}
            />
          </>
        }
      >
        <Loaded query={jobs}>
          {(list) => (
            <>
              <Table
                label="Jobs"
                rows={list.items}
                page={list}
                rowKey={(j) => j.id}
                actions={(j) =>
                  j.status === 'failed' && (
                    <Action
                      icon={RotateCcw}
                      label="Retry"
                      tone="blue"
                      on={j.label}
                      disabled={retry.isPending}
                      onClick={() => {
                        retry.mutate(j.id)
                      }}
                    />
                  )
                }
                empty="No jobs"
                columns={[
                  {
                    head: 'Job',
                    sort: 'kind',
                    cell: (j) => (
                      <span className="flex items-center gap-3 font-semibold">
                        <Tile icon={Cog} size="sm" />
                        {j.label}
                      </span>
                    ),
                  },
                  { head: 'Status', sort: 'status', cell: (j) => <Status job={j} /> },
                  { head: 'Started', sort: 'created', cell: (j) => <When at={j.createdAt} /> },
                  {
                    head: 'Result',
                    cell: (j) => (
                      <>
                        {j.note}
                        {j.lastError && <span className="text-danger-text">{j.lastError}</span>}
                      </>
                    ),
                  },
                ]}
              />
            </>
          )}
        </Loaded>
      </ListCard>
    </div>
  )
}

const STATUS = {
  queued: ['waiting', 'Waiting'],
  running: ['info', 'Running'],
  succeeded: ['done', 'Done'],
  failed: ['problem', 'Failed'],
} as const

function Status({ job }: { job: Job }) {
  const [tone, label] = STATUS[job.status]
  return (
    <StatusPill tone={tone}>
      {label}
      {job.status === 'running' &&
        job.total > 0 &&
        ` ${String(job.progress)} of ${String(job.total)}`}
      {job.status === 'queued' &&
        job.attempts > 0 &&
        `, tried ${String(job.attempts)} of ${String(job.maxAttempts)}`}
    </StatusPill>
  )
}
