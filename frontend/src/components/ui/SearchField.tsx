import { useEffect, useState } from 'react'
import { Search } from 'lucide-react'
import { TextField } from './Field'
import { useFilters, useSettled } from './filters'

/** A search box whose text goes into the URL once typing pauses. */
export function SearchField({
  label,
  name = 'search',
  placeholder,
}: {
  label: string
  name?: string
  placeholder?: string
}) {
  const filters = useFilters()
  const inUrl = filters.get(name)
  const [text, setText] = useState(inUrl)
  const settled = useSettled(text)
  useEffect(() => {
    if (settled.trim() !== inUrl) filters.set(name, settled.trim())
    // Only when the typing settles: the rest is new on every render.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [settled])
  return (
    <div className="relative min-w-56 sm:flex-1">
      <Search
        className="pointer-events-none absolute top-1/2 left-3 z-1 size-4 -translate-y-1/2 text-fg-3"
        aria-hidden
      />
      <TextField
        labelAt="hidden"
        type="search"
        label={label}
        placeholder={placeholder}
        value={text}
        onChange={(e) => {
          setText(e.target.value)
        }}
      />
    </div>
  )
}
