import { useState } from 'react'
import { keepPreviousData, useMutation, useQuery } from '@tanstack/react-query'
import { Eye, Mail, RotateCcw, Send } from 'lucide-react'
import { api, body, type Schema } from '@/api/client'
import { fieldError } from '@/api/query-client'
import { useMe } from '@/auth/me'
import { Action } from '@/components/ui/Action'
import { Button } from '@/components/ui/Button'
import { Card, ListCard } from '@/components/ui/Card'
import { Dialog } from '@/components/ui/Dialog'
import { TextField } from '@/components/ui/Field'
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

type Email = Schema['Email']

const STATUS = {
  queued: ['waiting', 'Waiting'],
  sent: ['done', 'Sent'],
  failed: ['problem', 'Failed'],
} as const

export function EmailsPage() {
  const { get, set, page, size, sort } = useFilters()
  const [search, status] = [get('search'), get('status')]
  const emails = useQuery({
    queryKey: ['emails', search, status, page, size, sort],
    queryFn: () =>
      body(
        api.GET('/api/v1/admin/emails', {
          params: {
            query: given({
              search,
              status: status as Email['status'],
              page,
              size,
              sort: sort as 'to',
            }),
          },
        }),
      ),
    placeholderData: keepPreviousData,
  })
  const [reading, setReading] = useState<Email | null>(null)
  const retry = useMutation({
    mutationFn: (id: string) =>
      api.POST('/api/v1/admin/emails/{id}/retry', { params: { path: { id } } }),
    onSuccess: () => {
      toast('Trying again.')
    },
  })
  return (
    <div className="flex flex-col gap-4">
      <PageHeader
        title="Emails"
        description="What the app has sent. Open one to read it; private links, such as to set a password, are left out."
      />
      <Card
        icon={Send}
        title="Check that email works"
        description="Sends a short message to any address."
      >
        <SendTest />
      </Card>
      <ListCard
        filters={
          <>
            <SearchField label="Search" placeholder="Address or subject" />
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
        <Loaded query={emails}>
          {(list) => (
            <>
              <Table
                label="Emails"
                rows={list.items}
                page={list}
                rowKey={(e) => e.id}
                actions={(e) => (
                  <>
                    <Action
                      icon={Eye}
                      label="Read"
                      tone="green"
                      on={e.subject}
                      onClick={() => {
                        setReading(e)
                      }}
                    />
                    {e.status === 'failed' && (
                      <Action
                        icon={RotateCcw}
                        label="Retry"
                        tone="blue"
                        on={e.subject}
                        disabled={retry.isPending}
                        onClick={() => {
                          retry.mutate(e.id)
                        }}
                      />
                    )}
                  </>
                )}
                empty="No emails"
                columns={[
                  {
                    head: 'To',
                    sort: 'to',
                    cell: (e) => (
                      <span className="flex items-center gap-3 font-semibold">
                        <Tile icon={Mail} size="sm" />
                        {e.to}
                      </span>
                    ),
                  },
                  {
                    head: 'Subject',
                    sort: 'subject',
                    cell: (e) => (
                      <button
                        type="button"
                        className="text-left hover:underline"
                        onClick={() => {
                          setReading(e)
                        }}
                      >
                        {e.subject}
                      </button>
                    ),
                  },
                  {
                    head: 'Status',
                    sort: 'status',
                    cell: (e) => (
                      <StatusPill tone={STATUS[e.status][0]}>{STATUS[e.status][1]}</StatusPill>
                    ),
                  },
                  {
                    head: 'When',
                    sort: 'when',
                    cell: (e) => <When at={e.sentAt ?? e.createdAt} />,
                  },
                  {
                    head: 'Problem',
                    cell: (e) =>
                      e.lastError && <span className="text-danger-text">{e.lastError}</span>,
                  },
                ]}
              />
            </>
          )}
        </Loaded>
      </ListCard>
      {reading && (
        <ReadEmail
          email={reading}
          onClose={() => {
            setReading(null)
          }}
        />
      )}
    </div>
  )
}

/** What an email said. It is drawn in a frame of its own, where nothing runs. */
function ReadEmail({ email, onClose }: { email: Email; onClose: () => void }) {
  const opened = useQuery({
    queryKey: ['emails', 'one', email.id],
    queryFn: () =>
      body(api.GET('/api/v1/admin/emails/{id}', { params: { path: { id: email.id } } })),
  })
  return (
    <Dialog wide icon={Mail} title={email.subject} onClose={onClose}>
      <p className="mb-3 text-[13px] text-fg-3">
        To {email.to} · <When at={email.sentAt ?? email.createdAt} />
      </p>
      <Loaded query={opened}>
        {(e) =>
          e.html ? (
            <iframe
              title={email.subject}
              sandbox=""
              srcDoc={e.html}
              className="h-[60dvh] w-full rounded-field border border-line"
            />
          ) : (
            <p className="text-fg-2">This email was sent before copies were kept.</p>
          )
        }
      </Loaded>
    </Dialog>
  )
}

function SendTest() {
  const [to, setTo] = useState(useMe().email)
  const test = useMutation({
    mutationFn: () => api.POST('/api/v1/admin/emails/test', { body: { to } }),
    onSuccess: () => {
      toast(`A test is on its way to ${to}.`)
    },
  })
  return (
    <form
      noValidate
      className="flex flex-wrap items-start gap-3"
      onSubmit={(e) => {
        e.preventDefault()
        test.mutate()
      }}
    >
      <div className="min-w-56 flex-1">
        <TextField
          icon={Mail}
          label="To"
          type="email"
          value={to}
          error={fieldError(test.error, 'to')}
          onChange={(e) => {
            setTo(e.target.value)
          }}
        />
      </div>
      <Button type="submit" className="sm:mt-[26px] sm:h-9.5" disabled={test.isPending}>
        Send a test
      </Button>
    </form>
  )
}
