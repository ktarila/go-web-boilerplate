import { useState, type ComponentProps } from 'react'
import { keepPreviousData, useQuery } from '@tanstack/react-query'
import { api, body, type Schema } from '@/api/client'
import type { Option } from './Combobox'
import { SelectField } from './Field'
import { useSettled } from './filters'

type Field = Omit<
  ComponentProps<typeof SelectField>,
  'options' | 'selected' | 'onSearch' | 'busy' | 'value' | 'onChange'
>

/**
 * A combo box whose choices come from data: the server searches them as the
 * person types, and answers with a few at a time.
 */
export function SearchSelect({
  kind,
  value,
  onChange,
  fixed = [],
  emptyHint,
  hint,
  ...field
}: Field & {
  /** Which list: one of the paths under /api/v1/options. */
  kind: 'agents'
  value: string
  onChange: (value: string) => void
  /** Choices that are not data, such as "Nobody", listed first. */
  fixed?: Option[]
  /** Said when the list holds nothing at all. */
  emptyHint?: string | undefined
}) {
  const [text, setText] = useState('')
  const [chosen, setChosen] = useState<Option | null>(null)
  const known =
    fixed.find((o) => o.value === value) ?? (chosen?.value === value ? chosen : undefined)
  // Choosing puts the name in the box: that is not something to search for.
  const typed = text === known?.label ? '' : text.trim()
  const search = useSettled(typed)
  const found = useQuery({
    queryKey: ['options', kind, search, value],
    queryFn: (): Promise<Schema['FoundOptions']> =>
      body(api.GET(`/api/v1/options/${kind}`, { params: { query: { search, value } } })),
    placeholderData: keepPreviousData,
    staleTime: 60_000,
  })
  const options = found.data?.options ?? []
  const named = found.data?.selected?.value === value ? found.data.selected : null
  const empty = found.data && !search && options.length === 0
  return (
    <SelectField
      {...field}
      hint={hint ?? (empty ? emptyHint : undefined)}
      value={value}
      selected={known ?? named ?? { value, label: value ? '…' : (fixed[0]?.label ?? 'Choose…') }}
      options={[
        // The few that are not data stay findable as the server's are.
        ...fixed.filter((o) => o.label.toLowerCase().includes(typed.toLowerCase())),
        ...options.filter((o) => !fixed.some((f) => f.value === o.value)),
      ]}
      busy={found.isFetching || typed !== search}
      onSearch={setText}
      onChange={(next) => {
        setChosen([...fixed, ...options].find((o) => o.value === next) ?? null)
        onChange(next)
      }}
    />
  )
}
