import { Lock, RotateCcw, type LucideIcon } from 'lucide-react'
import type { Schema } from '@/api/client'
import type { StatusTone } from '@/components/ui/StatusPill'

type Summary = Schema['TicketSummary']

/** Each place of the workflow (internal/tickets/workflow.go), in words. */
export const PLACES: Record<Summary['place'], { label: string; tone: StatusTone; about: string }> =
  {
    open: { label: 'Open', tone: 'waiting', about: 'Waiting for an answer' },
    answered: { label: 'Answered', tone: 'info', about: 'Waiting for the person who asked' },
    closed: { label: 'Closed', tone: 'done', about: 'Finished' },
  }

/** An icon for a move of the workflow. One without gets a plain arrow. */
export const MOVES: Partial<Record<string, LucideIcon>> = { close: Lock, reopen: RotateCcw }

export const PRIORITIES: Record<Summary['priority'], string> = {
  low: 'Low',
  normal: 'Normal',
  high: 'High',
}

export const options = (words: Record<string, string>, any: string) => [
  { value: '', label: any },
  ...Object.entries(words).map(([value, label]) => ({ value, label })),
]
