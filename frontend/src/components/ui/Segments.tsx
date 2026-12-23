import { cn } from '@/lib/cn'

/** A choice of a few, all in sight. */
export function Segments({
  label,
  options,
  value,
  onChange,
}: {
  label: string
  options: { value: string; label: string }[]
  value: string
  onChange: (value: string) => void
}) {
  return (
    <div
      role="group"
      aria-label={label}
      className="flex max-w-full min-w-0 [scrollbar-width:none] gap-px overflow-x-auto rounded-field bg-sunken p-0.5 max-sm:w-full [&::-webkit-scrollbar]:hidden"
    >
      {options.map((o) => (
        <button
          key={o.value}
          type="button"
          aria-pressed={o.value === value}
          onClick={() => {
            onChange(o.value)
          }}
          className={cn(
            // Grows to fill the row, never shrinks: what does not fit is scrolled to.
            'h-9 shrink-0 rounded-field px-3 text-[13px] whitespace-nowrap transition-colors max-sm:grow max-sm:px-3 sm:h-8',
            o.value === value
              ? 'bg-ink font-semibold text-on-ink'
              : 'font-medium text-fg-2 hover:text-fg',
          )}
        >
          {o.label}
        </button>
      ))}
    </div>
  )
}
