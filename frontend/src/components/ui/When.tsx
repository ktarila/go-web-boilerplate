import { when } from '@/lib/date'

/** A day and time, on one line. */
export function When({ at }: { at: string }) {
  return (
    <time dateTime={at} className="whitespace-nowrap">
      {when(at)}
    </time>
  )
}
