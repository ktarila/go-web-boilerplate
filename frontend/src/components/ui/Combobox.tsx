import { useRef, useState } from 'react'
import { Combobox as Base } from '@base-ui/react/combobox'
import { Check, ChevronsUpDown, Search } from 'lucide-react'
import { cn } from '@/lib/cn'

export interface Option {
  value: string
  label: string
}

/**
 * A drop-down whose options can be searched. With onSearch the options are
 * found elsewhere as the person types, and `selected` names what is chosen,
 * which may not be among them.
 */
export function Combobox({
  options,
  value,
  onChange,
  label,
  className,
  selected,
  onSearch,
  busy,
  ...control
}: {
  options: Option[]
  value: string
  onChange: (value: string) => void
  /** What is being chosen, for the list. */
  label: string
  id?: string
  className?: string
  selected?: Option | null
  onSearch?: (text: string) => void
  busy?: boolean
  'aria-label'?: string
  'aria-invalid'?: true | undefined
  'aria-describedby'?: string | undefined
}) {
  const trigger = useRef<HTMLButtonElement>(null)
  // Inside a Dialog the list must be in it too, or the Dialog covers it.
  const [dialog, setDialog] = useState<HTMLElement | null>(null)
  return (
    <Base.Root
      items={options}
      value={selected !== undefined ? selected : (options.find((o) => o.value === value) ?? null)}
      isItemEqualToValue={(a: Option, b: Option) => a.value === b.value}
      {...(onSearch && { filter: null, onInputValueChange: onSearch })}
      onOpenChange={(open) => {
        if (open) setDialog(trigger.current?.closest('dialog') ?? null)
      }}
      onValueChange={(option) => {
        if (option) onChange(option.value)
      }}
      autoHighlight
    >
      <Base.Trigger
        ref={trigger}
        {...control}
        className={cn(
          className,
          'flex items-center justify-between gap-2 text-left data-popup-open:border-accent',
        )}
      >
        <span className="truncate">
          <Base.Value />
        </span>
        <ChevronsUpDown className="size-4 shrink-0 text-fg-3" aria-hidden />
      </Base.Trigger>
      <Base.Portal {...(dialog && { container: dialog })}>
        {/* Fixed, or inside a Dialog the list makes the Dialog scroll. */}
        <Base.Positioner sideOffset={4} align="start" positionMethod="fixed" className="z-40">
          <Base.Popup
            aria-label={label}
            className="w-(--anchor-width) min-w-44 max-w-[calc(100vw-2rem)] animate-rise overflow-hidden rounded-field border border-line-strong bg-surface text-fg "
          >
            <div className="relative border-b border-line">
              <Search
                className="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-fg-3"
                aria-hidden
              />
              <Base.Input
                aria-label={`Search ${label.toLowerCase()}`}
                placeholder="Search…"
                className="h-11 w-full bg-transparent pr-3 pl-9 text-base outline-none placeholder:text-fg-3 sm:h-9 sm:text-sm"
              />
            </div>
            <Base.Empty className="text-fg-3 not-empty:px-3 not-empty:py-4 not-empty:text-center">
              {busy ? 'Searching…' : 'Nothing matches'}
            </Base.Empty>
            <Base.List className="max-h-72 overflow-y-auto not-empty:p-1">
              {(option: Option) => (
                <Base.Item
                  key={option.value}
                  value={option}
                  className="flex min-h-11 cursor-default items-center justify-between gap-2 px-2.5 py-1.5 outline-none data-highlighted:bg-sunken sm:min-h-8.5 rounded-field data-selected:font-medium"
                >
                  {option.label}
                  <Base.ItemIndicator>
                    <Check className="size-4 text-accent-text" aria-hidden />
                  </Base.ItemIndicator>
                </Base.Item>
              )}
            </Base.List>
          </Base.Popup>
        </Base.Positioner>
      </Base.Portal>
    </Base.Root>
  )
}
