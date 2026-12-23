import { useState } from 'react'
import { keepPreviousData, useQuery } from '@tanstack/react-query'
import { Plus } from 'lucide-react'
import { Link } from 'react-router'
import { api, body, type Schema } from '@/api/client'
import { useCan } from '@/auth/can'
import { Button } from '@/components/ui/Button'
import { ListCard } from '@/components/ui/Card'
import { ExportButton, Exports } from '@/components/ui/Exports'
import { SelectField } from '@/components/ui/Field'
import { Loaded } from '@/components/ui/Loaded'
import { PageHeader } from '@/components/ui/PageHeader'
import { SearchField } from '@/components/ui/SearchField'
import { Segments } from '@/components/ui/Segments'
import { StatusPill } from '@/components/ui/StatusPill'
import { Table, type Column } from '@/components/ui/Table'
import { When } from '@/components/ui/When'
import { given, useFilters } from '@/components/ui/filters'
import { OpenTicket } from './OpenTicket'
import { options, PLACES, PRIORITIES } from './words'

type Summary = Schema['TicketSummary']

/** Every ticket for an agent; for a member, their own. The server decides which. */
export function TicketsPage() {
  const { get, set, page, size, sort } = useFilters()
  const [opening, setOpening] = useState(false)
  const agent = useCan('assignTicket')
  const [search, place, priority, mine] = [
    get('search'),
    get('place'),
    get('priority'),
    get('mine'),
  ]
  const tickets = useQuery({
    // The key starts with the table's name, so a live update refreshes it.
    queryKey: ['tickets', 'list', search, place, priority, mine, page, size, sort],
    queryFn: () =>
      body(
        api.GET('/api/v1/tickets', {
          params: {
            query: {
              ...given({
                search,
                place: place as 'open',
                priority: priority as 'low',
                page,
                size,
                sort: sort as 'number',
              }),
              ...(mine && { mine: true }),
            },
          },
        }),
      ),
    placeholderData: keepPreviousData,
  })
  return (
    <div className="flex flex-col gap-4">
      <PageHeader
        title="Tickets"
        description={agent ? 'What people have asked for' : 'What you have asked for'}
        actions={
          <>
            <ExportButton kind="tickets" filters={{ search, place, priority, mine, sort }} />
            <Button
              onClick={() => {
                setOpening(true)
              }}
            >
              <Plus className="size-4" aria-hidden />
              Open a ticket
            </Button>
          </>
        }
      />
      <Exports kind="tickets" />
      <ListCard
        filters={
          <>
            <SearchField label="Search" placeholder="Title, person or number" />
            <div className="w-40 max-sm:w-full">
              <SelectField
                labelAt="hidden"
                label="Priority"
                value={priority}
                onChange={(value) => {
                  set('priority', value)
                }}
                options={options(PRIORITIES, 'Any priority')}
              />
            </div>
            <Segments
              label="Status"
              value={place}
              onChange={(value) => {
                set('place', value)
              }}
              options={[
                { value: '', label: 'All' },
                ...Object.entries(PLACES).map(([value, { label }]) => ({ value, label })),
              ]}
            />
            {agent && (
              <Segments
                label="Whose"
                value={mine}
                onChange={(value) => {
                  set('mine', value)
                }}
                options={[
                  { value: '', label: 'Everyone’s' },
                  { value: 'yes', label: 'Mine' },
                ]}
              />
            )}
          </>
        }
      >
        <Loaded query={tickets}>
          {(list) => (
            <Table
              label="Tickets"
              rows={list.items}
              page={list}
              rowKey={(t) => t.id}
              rowTo={(t) => `/app/tickets/${t.id}`}
              empty="No tickets found"
              columns={columns(agent)}
            />
          )}
        </Loaded>
      </ListCard>
      {opening && (
        <OpenTicket
          onClose={() => {
            setOpening(false)
          }}
        />
      )}
    </div>
  )
}

const columns = (agent: boolean): Column<Summary>[] => [
  {
    head: 'Ticket',
    sort: 'number',
    cell: (t) => (
      <>
        <Link
          to={`/app/tickets/${t.id}`}
          className="font-semibold hover:text-accent-text hover:underline"
        >
          {t.title}
        </Link>
        <div className="text-[13px] text-fg-3">
          #{t.number}
          {agent && ` from ${t.author}`}
        </div>
      </>
    ),
  },
  {
    head: 'Status',
    cell: (t) => <StatusPill tone={PLACES[t.place].tone}>{PLACES[t.place].label}</StatusPill>,
  },
  {
    head: 'Priority',
    sort: 'priority',
    cell: (t) =>
      t.priority === 'high' ? (
        <StatusPill tone="problem">High</StatusPill>
      ) : (
        <span className="text-fg-2">{PRIORITIES[t.priority]}</span>
      ),
  },
  { head: 'With', cell: (t) => t.assignee || <span className="text-fg-3">Nobody yet</span> },
  { head: 'Updated', sort: 'updated', cell: (t) => <When at={t.updatedAt} /> },
]
