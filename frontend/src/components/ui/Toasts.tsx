import { CircleCheck, TriangleAlert, X } from 'lucide-react'
import { Tile } from './Tile'
import { dismiss, useToasts } from './toast'

/** Where toast() messages appear. Always on the page, so they are read out. */
export function Toasts() {
  const messages = useToasts()
  return (
    <div
      aria-live="polite"
      className="pointer-events-none fixed inset-x-4 bottom-4 z-50 flex flex-col items-end gap-2"
    >
      {messages.map(({ id, text, tone }) => {
        const Icon = tone === 'error' ? TriangleAlert : CircleCheck
        return (
          <div
            key={id}
            className="pointer-events-auto flex max-w-md items-center gap-3 animate-rise rounded-field border-2 border-ink bg-surface py-2 pr-2 pl-2 text-sm font-medium text-fg "
          >
            <Tile icon={Icon} {...(tone === 'error' && { tone: 'red' as const })} size="sm" />
            <span className="min-w-0 break-words">{text}</span>
            <button
              type="button"
              aria-label="Dismiss"
              onClick={() => {
                dismiss(id)
              }}
              className="flex size-8 shrink-0 items-center justify-center rounded-field text-fg-3 hover:bg-sunken"
            >
              <X className="size-4" aria-hidden />
            </button>
          </div>
        )
      })}
    </div>
  )
}
