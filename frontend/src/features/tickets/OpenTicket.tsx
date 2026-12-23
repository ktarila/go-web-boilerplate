import { useState } from 'react'
import { useMutation } from '@tanstack/react-query'
import { MessageSquarePlus } from 'lucide-react'
import { useNavigate } from 'react-router'
import { api, body, type Schema } from '@/api/client'
import { fieldError } from '@/api/query-client'
import { Button } from '@/components/ui/Button'
import { Dialog, DialogButtons } from '@/components/ui/Dialog'
import { SelectField, TextAreaField, TextField } from '@/components/ui/Field'
import { toast } from '@/components/ui/toast'
import { PRIORITIES } from './words'

/**
 * The form that opens a ticket. The server checks it (tickets.Open) and answers
 * with a message for each field; fieldError puts each beside its box.
 */
export function OpenTicket({ onClose }: { onClose: () => void }) {
  const navigate = useNavigate()
  const [ticket, setTicket] = useState<Schema['NewTicket']>({
    title: '',
    body: '',
    priority: 'normal',
  })
  const open = useMutation({
    mutationFn: () => body(api.POST('/api/v1/tickets', { body: ticket })),
    onSuccess: ({ id, number }) => {
      toast(`Ticket #${String(number)} is open. An agent will answer it.`)
      void navigate(`/app/tickets/${id}`)
    },
  })
  return (
    <Dialog title="Open a ticket" icon={MessageSquarePlus} onClose={onClose}>
      <form
        noValidate
        className="flex flex-col gap-4"
        onSubmit={(e) => {
          e.preventDefault()
          open.mutate()
        }}
      >
        <TextField
          label="Title"
          placeholder="What do you need?"
          value={ticket.title}
          error={fieldError(open.error, 'title')}
          onChange={(e) => {
            setTicket({ ...ticket, title: e.target.value })
          }}
        />
        <TextAreaField
          label="Details"
          rows={6}
          value={ticket.body}
          error={fieldError(open.error, 'body')}
          onChange={(e) => {
            setTicket({ ...ticket, body: e.target.value })
          }}
        />
        <SelectField
          label="Priority"
          value={ticket.priority}
          error={fieldError(open.error, 'priority')}
          onChange={(priority) => {
            setTicket({ ...ticket, priority: priority as typeof ticket.priority })
          }}
          options={Object.entries(PRIORITIES).map(([value, label]) => ({ value, label }))}
        />
        <DialogButtons>
          <Button variant="secondary" onClick={onClose}>
            Cancel
          </Button>
          <Button type="submit" disabled={open.isPending}>
            Open the ticket
          </Button>
        </DialogButtons>
      </form>
    </Dialog>
  )
}
