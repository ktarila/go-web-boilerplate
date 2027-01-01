import type { ReactNode } from 'react'
import { cn } from '@/lib/cn'
import { isBad, type Step, type Trace } from './traces'

/** The status of a request, or that a job failed. */
export function Outcome({ trace: t }: { trace: Trace }) {
  const bad = isBad(t)
  const said = t.status ? String(t.status) : t.failed ? 'failed' : 'done'
  return <span className={cn(bad && 'bg-danger-soft px-1 text-danger-text')}>{said}</span>
}

export const Answer = ({ yes }: { yes: boolean | undefined }) =>
  yes ? <span className="text-fg-2">granted</span> : <Warning>refused</Warning>

export function Place({ step: s }: { step: Pick<Step, 'file' | 'line'> }) {
  if (!s.file) return null
  return (
    <span className="break-all text-fg-2">
      {s.file}
      {s.line ? `:${String(s.line)}` : ''}
    </span>
  )
}

export function Warning({ children }: { children: ReactNode }) {
  return <span className="bg-danger-soft px-1 text-danger-text">{children}</span>
}

export function Code({ children }: { children: string | undefined }) {
  if (!children) return null
  return <pre className="mt-1 overflow-x-auto bg-raised p-2 whitespace-pre-wrap">{children}</pre>
}
