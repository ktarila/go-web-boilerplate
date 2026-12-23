import { useEffect, useId, useRef, type ReactNode } from 'react'
import { X, type LucideIcon } from 'lucide-react'
import { cn } from '@/lib/cn'
import { Tile } from './Tile'

/** A question over the page. The browser's own dialog traps focus, and Esc closes it. */
export function Dialog({
  title,
  icon,
  tone,
  wide,
  onClose,
  children,
}: {
  title: string
  icon: LucideIcon
  tone?: 'red' | undefined
  /** For long reading: wider, and scrolls inside. */
  wide?: boolean
  onClose: () => void
  children: ReactNode
}) {
  const ref = useRef<HTMLDialogElement>(null)
  const id = useId()
  useEffect(() => {
    ref.current?.showModal()
  }, [])
  return (
    <dialog
      ref={ref}
      aria-labelledby={id}
      onClose={onClose}
      className={cn(
        'm-auto w-full rounded-block bg-surface text-fg backdrop:bg-black/60 open:animate-rise max-sm:max-w-[calc(100vw-2rem)]',
        wide ? 'max-h-[calc(100dvh-2rem)] max-w-3xl overflow-y-auto' : 'max-w-lg',
      )}
    >
      <div className="flex items-center gap-3 border-b border-line py-3 pr-3 pl-5">
        <Tile icon={icon} {...(tone && { tone })} />
        <h2 id={id} className="min-w-0 flex-1 text-[15px] font-semibold">
          {title}
        </h2>
        <button
          type="button"
          aria-label="Close"
          onClick={() => ref.current?.close()}
          className="flex size-9 shrink-0 items-center justify-center rounded-field text-fg-3 hover:bg-sunken hover:text-fg"
        >
          <X className="size-4.5" aria-hidden />
        </button>
      </div>
      <div className="p-5">{children}</div>
    </dialog>
  )
}

/** The buttons at the end of a Dialog. */
export function DialogButtons({ children }: { children: ReactNode }) {
  return (
    <div className="-mx-5 mt-6 -mb-5 flex flex-wrap justify-end gap-2 rounded-b-block border-t border-line bg-raised px-5 py-3.5">
      {children}
    </div>
  )
}
