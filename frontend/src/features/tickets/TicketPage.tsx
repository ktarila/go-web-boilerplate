import { useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Lock, RotateCcw, Send } from 'lucide-react'
import { useParams } from 'react-router'
import { api, body, type Schema } from '@/api/client'
import { fieldError } from '@/api/query-client'
import { useMe } from '@/auth/me'
import { Avatar } from '@/components/ui/Avatar'
import { Button } from '@/components/ui/Button'
import { Card } from '@/components/ui/Card'
import { TextAreaField } from '@/components/ui/Field'
import { Loaded } from '@/components/ui/Loaded'
import { PageHeader } from '@/components/ui/PageHeader'
import { SearchSelect } from '@/components/ui/SearchSelect'
import { StatusPill } from '@/components/ui/StatusPill'
import { toast } from '@/components/ui/toast'
import { When } from '@/components/ui/When'
import { cn } from '@/lib/cn'
import { PLACES, PRIORITIES } from './words'

type Ticket = Schema['Ticket']

export function TicketPage() {
  const { id = '' } = useParams()
  const ticket = useQuery({
    queryKey: ['tickets', id],
    queryFn: () => body(api.GET('/api/v1/tickets/{id}', { params: { path: { id } } })),
  })
  return <Loaded query={ticket}>{(t) => <Details ticket={t} />}</Loaded>
}

function Details({ ticket: t }: { ticket: Ticket }) {
  return (
    <div className="flex flex-col gap-4">
      <PageHeader
        under={{ to: '/app/tickets', label: 'Tickets' }}
        title={t.title}
        description={`Ticket #${String(t.number)}, opened by ${t.author}`}
      />
      <div className="grid items-start gap-4 lg:grid-cols-[minmax(0,1fr)_18rem]">
        <div className="flex min-w-0 flex-col gap-4">
          <ol aria-label="Messages" className="flex flex-col gap-2">
            <Message author={t.author} authorId={t.authorId} at={t.createdAt} text={t.body} />
            {t.replies.map((r) => (
              <Message
                key={r.id}
                author={r.author}
                authorId={r.authorId}
                at={r.createdAt}
                text={r.body}
              />
            ))}
          </ol>
          {t.can.reply && <ReplyForm ticket={t} />}
        </div>
        <Side ticket={t} />
      </div>
    </div>
  )
}

function Message({
  author,
  authorId,
  at,
  text,
}: {
  author: string
  authorId: string
  at: string
  text: string
}) {
  const mine = useMe().id === authorId
  return (
    <li className={cn('flex gap-3 rounded-card p-4', mine ? 'bg-accent-soft' : 'bg-surface')}>
      <Avatar name={author} />
      <div className="min-w-0 flex-1">
        <p className="flex flex-wrap items-baseline gap-x-2">
          <span className="font-semibold">{author}</span>
          <span className={cn('text-[13px]', mine ? 'text-fg-2' : 'text-fg-3')}>
            <When at={at} />
          </span>
        </p>
        <p className="mt-1 text-[15px] leading-relaxed whitespace-pre-line wrap-anywhere">{text}</p>
      </div>
    </li>
  )
}

/** Every change to a ticket answers with the ticket as it now is. */
const useSaved = () => {
  const queryClient = useQueryClient()
  return (t: Ticket) => {
    queryClient.setQueryData(['tickets', t.id], t)
  }
}

function ReplyForm({ ticket: t }: { ticket: Ticket }) {
  const [text, setText] = useState('')
  const saved = useSaved()
  const reply = useMutation({
    mutationFn: () =>
      body(
        api.POST('/api/v1/tickets/{id}/replies', {
          params: { path: { id: t.id } },
          body: { body: text },
        }),
      ),
    onSuccess: (next) => {
      saved(next)
      setText('')
    },
  })
  return (
    <Card>
      <form
        noValidate
        className="flex flex-col gap-3"
        onSubmit={(e) => {
          e.preventDefault()
          reply.mutate()
        }}
      >
        <TextAreaField
          label="Your reply"
          rows={4}
          value={text}
          error={fieldError(reply.error, 'body')}
          onChange={(e) => {
            setText(e.target.value)
          }}
        />
        <Button type="submit" className="self-end" disabled={reply.isPending}>
          <Send className="size-4" aria-hidden />
          Send reply
        </Button>
      </form>
    </Card>
  )
}

function Side({ ticket: t }: { ticket: Ticket }) {
  const saved = useSaved()
  const params = { path: { id: t.id } }
  const assign = useMutation({
    mutationFn: (assigneeId: string) =>
      body(api.PUT('/api/v1/tickets/{id}/assignee', { params, body: { assigneeId } })),
    onSuccess: saved,
  })
  const move = useMutation({
    mutationFn: (transition: 'close' | 'reopen') =>
      body(api.POST('/api/v1/tickets/{id}/moves', { params, body: { transition, reason: '' } })),
    onSuccess: (next) => {
      saved(next)
      toast(next.place === 'closed' ? 'Ticket closed.' : 'Ticket opened again.')
    },
  })
  const place = PLACES[t.place]
  return (
    <Card title="Details">
      <div className="flex flex-col gap-5">
        <dl className="grid grid-cols-[auto_1fr] items-center gap-x-4 gap-y-3 text-[13px] [&>dt]:text-fg-3">
          <dt>Status</dt>
          <dd>
            <StatusPill tone={place.tone}>{place.label}</StatusPill>
          </dd>
          <dt>Priority</dt>
          <dd className="font-medium">{PRIORITIES[t.priority]}</dd>
          <dt>Updated</dt>
          <dd className="font-medium">
            <When at={t.updatedAt} />
          </dd>
          {!t.can.assign && (
            <>
              <dt>With</dt>
              <dd className="font-medium">{t.assignee || 'Nobody yet'}</dd>
            </>
          )}
        </dl>
        {t.can.assign && (
          <SearchSelect
            kind="agents"
            label="With"
            value={t.assigneeId}
            fixed={[{ value: '', label: 'Nobody yet' }]}
            error={fieldError(assign.error, 'assigneeId')}
            onChange={(id) => {
              assign.mutate(id)
            }}
          />
        )}
        {/* The workflow says which moves there are; answering is what a reply does. */}
        {t.moves
          .filter((m) => m.name !== 'answer')
          .map((m) => (
            <div key={m.name} className="flex flex-col gap-1.5">
              <Button
                variant="outline"
                disabled={Boolean(m.reason) || move.isPending}
                onClick={() => {
                  move.mutate(m.name as 'close')
                }}
              >
                {m.name === 'close' ? (
                  <Lock className="size-4" aria-hidden />
                ) : (
                  <RotateCcw className="size-4" aria-hidden />
                )}
                {m.label} ticket
              </Button>
              {m.reason && <p className="text-xs text-fg-3">{m.reason}</p>}
            </div>
          ))}
      </div>
    </Card>
  )
}
