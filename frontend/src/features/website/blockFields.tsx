import { useRef, useState, type ReactNode } from 'react'
import { ImagePlus, Plus, Trash2 } from 'lucide-react'
import { Button } from '@/components/ui/Button'
import { SelectField, TextField } from '@/components/ui/Field'
import { type ICONS, type SiteLink } from '@/features/site/Blocks'
import { uploadPicture } from './uploadPicture'

// What the forms of the blocks are made of.

export const Grid = ({ children }: { children: ReactNode }) => (
  <div className="grid gap-4 sm:grid-cols-2">{children}</div>
)

export const Wide = ({ children }: { children: ReactNode }) => (
  <div className="min-w-0 sm:col-span-2">{children}</div>
)

const ICON_NAMES: Record<keyof typeof ICONS, string> = {
  eye: 'Eye',
  shield: 'Shield',
  file: 'Document',
  contrast: 'Light and dark',
  clock: 'Clock',
  users: 'People',
  scale: 'Scales',
  megaphone: 'Megaphone',
  award: 'Award',
  mail: 'Letter',
}

/** Which icon goes with a point. */
export function IconField({
  value,
  onChange,
  error,
}: {
  value: keyof typeof ICONS
  onChange: (icon: keyof typeof ICONS) => void
  error: string | undefined
}) {
  return (
    <SelectField
      label="Icon"
      value={value}
      onChange={(icon) => {
        onChange(icon as keyof typeof ICONS)
      }}
      options={Object.entries(ICON_NAMES).map(([name, label]) => ({ value: name, label }))}
      error={error}
    />
  )
}

/** A button's words and where it goes. Empty, it is left out. */
export function LinkFields({
  name,
  link,
  onChange,
  error,
}: {
  name: string
  link: SiteLink | null | undefined
  onChange: (link: SiteLink | null) => void
  error: (field: 'label' | 'href') => string | undefined
}) {
  const l = link ?? { label: '', href: '' }
  const set = (to: Partial<SiteLink>) => {
    const next = { ...l, ...to }
    onChange(next.label === '' && next.href === '' ? null : next)
  }
  return (
    <fieldset className="grid min-w-0 gap-3 rounded-card bg-raised p-4 sm:col-span-2 sm:grid-cols-2">
      <legend className="float-left mb-1 text-[13px] font-semibold sm:col-span-2">{name}</legend>
      <TextField
        label="Words"
        value={l.label}
        onChange={(e) => {
          set({ label: e.target.value })
        }}
        error={error('label')}
      />
      <TextField
        label="Goes to"
        placeholder="/opening-hours or https://…"
        value={l.href}
        onChange={(e) => {
          set({ href: e.target.value })
        }}
        error={error('href')}
      />
    </fieldset>
  )
}

/** A list of like things, such as questions, to add to and take from. */
export function Items<T>({
  name,
  items,
  onChange,
  blank,
  most,
  error,
  render,
}: {
  name: string
  items: T[]
  onChange: (items: T[]) => void
  blank: T
  most: number
  error: string | undefined
  render: (item: T, set: (item: T) => void, i: number) => ReactNode
}) {
  return (
    <div className="flex min-w-0 flex-col gap-3 sm:col-span-2">
      <ol className="flex flex-col gap-3">
        {items.map((it, i) => (
          // Items have no ids; the position is what they are.
          <li key={i} className="relative rounded-card bg-raised p-4 pr-14">
            <div className="grid gap-3 sm:grid-cols-2">
              {render(
                it,
                (next) => {
                  onChange(items.map((x, j) => (j === i ? next : x)))
                },
                i,
              )}
            </div>
            <button
              type="button"
              aria-label={`Remove ${name} ${String(i + 1)}`}
              onClick={() => {
                onChange(items.filter((_, j) => j !== i))
              }}
              className="absolute top-3 right-3 flex size-9 items-center justify-center rounded-field text-fg-3 hover:bg-danger-soft hover:text-danger-text"
            >
              <Trash2 className="size-4" aria-hidden />
            </button>
          </li>
        ))}
      </ol>
      {error && <p className="text-[13px] text-danger-text">{error}</p>}
      {items.length < most && (
        <Button
          variant="secondary"
          className="self-start"
          onClick={() => {
            onChange([...items, blank])
          }}
        >
          <Plus className="size-4" aria-hidden />
          Add a {name}
        </Button>
      )}
    </div>
  )
}

/** An uploaded picture, and a button to choose another. */
export function PictureField({
  address,
  onChange,
  error,
}: {
  address: string
  onChange: (address: string) => void
  error: string | undefined
}) {
  const input = useRef<HTMLInputElement>(null)
  const [busy, setBusy] = useState(false)
  return (
    <div className="flex min-w-0 flex-col gap-1.5">
      <span className="text-[13px] font-semibold text-fg-2">Picture</span>
      <div className="flex items-center gap-3">
        {address && <img src={address} alt="" className="size-16 rounded-[12px] object-cover" />}
        <Button variant="secondary" disabled={busy} onClick={() => input.current?.click()}>
          <ImagePlus className="size-4" aria-hidden />
          {busy ? 'Uploading…' : address ? 'Choose another' : 'Upload a picture'}
        </Button>
        <input
          ref={input}
          type="file"
          tabIndex={-1}
          aria-hidden
          accept="image/png,image/jpeg,image/gif,image/webp"
          className="hidden"
          onChange={(e) => {
            const file = e.target.files?.[0]
            e.target.value = ''
            if (!file) return
            setBusy(true)
            uploadPicture(file)
              .then(onChange)
              .catch(() => undefined) // already said
              .finally(() => {
                setBusy(false)
              })
          }}
        />
      </div>
      {error && <p className="text-[13px] text-danger-text">{error}</p>}
    </div>
  )
}
