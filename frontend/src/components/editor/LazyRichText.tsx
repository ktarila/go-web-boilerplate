import { lazy, Suspense } from 'react'
import type { RichTextProps } from './RichText'

const RichText = lazy(() => import('./RichText'))

/** The editor, downloaded only when a page shows one. */
export function LazyRichText(props: RichTextProps) {
  return (
    <Suspense
      fallback={
        <div className="flex flex-col gap-1.5">
          <span className="text-[13px] font-semibold text-fg-2">{props.label}</span>
          <div className="h-60 animate-pulse rounded-card bg-sunken" />
        </div>
      }
    >
      <RichText {...props} />
    </Suspense>
  )
}
