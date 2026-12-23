import { useRef, useState, type ReactNode } from 'react'
import { ImagePlus, Plus, Trash2 } from 'lucide-react'
import type { Schema } from '@/api/client'
import { LazyRichText } from '@/components/editor/LazyRichText'
import { Button } from '@/components/ui/Button'
import { SelectField, TextAreaField, TextField } from '@/components/ui/Field'
import { Segments } from '@/components/ui/Segments'
import { type ICONS, type Block, type SiteLink } from '@/features/site/Blocks'
import { uploadPicture } from './kinds'

/** What is wrong with a field of this block, named from the block: "hero.heading". */
export type ErrorOf = (field: string) => string | undefined

interface Props {
  block: Block
  onChange: (block: Block) => void
  error: ErrorOf
}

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

/** The boxes for one block, by its kind, and the anchor links may reach it by. */
export function BlockForm(props: Props) {
  const { block: b, onChange, error } = props
  return (
    <div className="flex flex-col gap-4">
      <Fields {...props} />
      <TextField
        label="Anchor"
        hint="Optional. A link to /#overview jumps to the block whose anchor is overview."
        placeholder="how-it-works"
        value={b.anchor}
        onChange={(e) => {
          onChange({ ...b, anchor: e.target.value })
        }}
        error={error('anchor')}
      />
    </div>
  )
}

function Fields({ block: b, onChange, error }: Props) {
  if (b.hero) {
    const h = b.hero
    const set = (to: Partial<Schema['HeroBlock']>) => {
      onChange({ ...b, hero: { ...h, ...to } })
    }
    return (
      <Grid>
        <TextField
          label="Small line above"
          value={h.eyebrow}
          onChange={(e) => {
            set({ eyebrow: e.target.value })
          }}
          error={error('hero.eyebrow')}
        />
        <TextField
          label="Heading"
          value={h.heading}
          onChange={(e) => {
            set({ heading: e.target.value })
          }}
          error={error('hero.heading')}
        />
        <Wide>
          <TextAreaField
            label="Text"
            value={h.text}
            onChange={(e) => {
              set({ text: e.target.value })
            }}
            error={error('hero.text')}
          />
        </Wide>
        <LinkFields
          name="First button"
          link={h.primary}
          onChange={(primary) => {
            set({ primary })
          }}
          error={(f) => error(`hero.primary.${f}`)}
        />
        <LinkFields
          name="Second button"
          link={h.secondary}
          onChange={(secondary) => {
            set({ secondary })
          }}
          error={(f) => error(`hero.secondary.${f}`)}
        />
        <Wide>
          <div className="flex flex-col gap-1.5">
            <span className="text-[13px] font-semibold text-fg-2">Beside the words</span>
            <Segments
              label="Beside the words"
              value={h.visual}
              onChange={(v) => {
                const visual = v as typeof h.visual
                set({ visual, ...(visual === 'card' && !h.card && { card: BLANK_CARD }) })
              }}
              options={[
                { value: 'card', label: 'A card of points' },
                { value: 'picture', label: 'A picture' },
                { value: 'none', label: 'Shapes' },
              ]}
            />
          </div>
        </Wide>
        {h.visual === 'card' && h.card && (
          <CardFields
            card={h.card}
            set={(card) => {
              set({ card })
            }}
            error={error}
          />
        )}
        {h.visual === 'picture' && (
          <>
            <PictureField
              address={h.picture}
              onChange={(picture) => {
                set({ picture })
              }}
              error={error('hero.picture')}
            />
            <TextField
              label="What the picture shows"
              hint="Read out to people who cannot see it"
              value={h.alt}
              onChange={(e) => {
                set({ alt: e.target.value })
              }}
              error={error('hero.alt')}
            />
          </>
        )}
      </Grid>
    )
  }
  if (b.proof) {
    const p = b.proof
    return (
      <Grid>
        <Items
          name="reassurance"
          items={p.items}
          error={error('proof.items')}
          onChange={(items) => {
            onChange({ ...b, proof: { ...p, items } })
          }}
          blank={{ icon: 'file' as const, title: '', text: '' }}
          most={4}
          render={(it, set, i) => (
            <>
              <SelectField
                label="Icon"
                value={it.icon}
                onChange={(icon) => {
                  set({ ...it, icon: icon as typeof it.icon })
                }}
                options={Object.entries(ICON_NAMES).map(([value, label]) => ({ value, label }))}
                error={error(`proof.items.${String(i)}.icon`)}
              />
              <TextField
                label="Title"
                value={it.title}
                onChange={(e) => {
                  set({ ...it, title: e.target.value })
                }}
                error={error(`proof.items.${String(i)}.title`)}
              />
              <Wide>
                <TextField
                  label="Text"
                  value={it.text}
                  onChange={(e) => {
                    set({ ...it, text: e.target.value })
                  }}
                  error={error(`proof.items.${String(i)}.text`)}
                />
              </Wide>
            </>
          )}
        />
      </Grid>
    )
  }
  if (b.steps) {
    const st = b.steps
    return (
      <Grid>
        <Heading
          value={st.heading}
          onChange={(heading) => {
            onChange({ ...b, steps: { ...st, heading } })
          }}
          error={error('steps.heading')}
        />
        <TextAreaField
          label="Text"
          rows={2}
          value={st.text}
          onChange={(e) => {
            onChange({ ...b, steps: { ...st, text: e.target.value } })
          }}
          error={error('steps.text')}
        />
        <Items
          name="step"
          items={st.items}
          error={error('steps.items')}
          onChange={(items) => {
            onChange({ ...b, steps: { ...st, items } })
          }}
          blank={{ label: '', title: '', text: '' }}
          most={6}
          render={(it, set, i) => (
            <>
              <TextField
                label="Small word after the number"
                placeholder="Register"
                value={it.label}
                onChange={(e) => {
                  set({ ...it, label: e.target.value })
                }}
                error={error(`steps.items.${String(i)}.label`)}
              />
              <TextField
                label="Title"
                value={it.title}
                onChange={(e) => {
                  set({ ...it, title: e.target.value })
                }}
                error={error(`steps.items.${String(i)}.title`)}
              />
              <Wide>
                <TextAreaField
                  label="Text"
                  rows={2}
                  value={it.text}
                  onChange={(e) => {
                    set({ ...it, text: e.target.value })
                  }}
                  error={error(`steps.items.${String(i)}.text`)}
                />
              </Wide>
            </>
          )}
        />
      </Grid>
    )
  }
  if (b.features) {
    const f = b.features
    return (
      <Grid>
        <Heading
          value={f.heading}
          onChange={(heading) => {
            onChange({ ...b, features: { ...f, heading } })
          }}
          error={error('features.heading')}
        />
        <TextAreaField
          label="Text"
          rows={2}
          value={f.text}
          onChange={(e) => {
            onChange({ ...b, features: { ...f, text: e.target.value } })
          }}
          error={error('features.text')}
        />
        <Items
          name="point"
          items={f.items}
          error={error('features.items')}
          onChange={(items) => {
            onChange({ ...b, features: { ...f, items } })
          }}
          blank={{ icon: 'eye' as const, title: '', text: '' }}
          most={12}
          render={(it, set, i) => (
            <>
              <SelectField
                label="Icon"
                value={it.icon}
                onChange={(icon) => {
                  set({ ...it, icon: icon as typeof it.icon })
                }}
                options={Object.entries(ICON_NAMES).map(([value, label]) => ({ value, label }))}
                error={error(`features.items.${String(i)}.icon`)}
              />
              <TextField
                label="Title"
                value={it.title}
                onChange={(e) => {
                  set({ ...it, title: e.target.value })
                }}
                error={error(`features.items.${String(i)}.title`)}
              />
              <Wide>
                <TextAreaField
                  label="Text"
                  rows={2}
                  value={it.text}
                  onChange={(e) => {
                    set({ ...it, text: e.target.value })
                  }}
                  error={error(`features.items.${String(i)}.text`)}
                />
              </Wide>
            </>
          )}
        />
      </Grid>
    )
  }
  if (b.stats) {
    const s = b.stats
    return (
      <Grid>
        <Wide>
          <TextField
            label="Heading"
            hint="May be left empty"
            value={s.heading}
            onChange={(e) => {
              onChange({ ...b, stats: { ...s, heading: e.target.value } })
            }}
            error={error('stats.heading')}
          />
        </Wide>
        <Items
          name="figure"
          items={s.items}
          error={error('stats.items')}
          onChange={(items) => {
            onChange({ ...b, stats: { ...s, items } })
          }}
          blank={{ value: '', label: '' }}
          most={6}
          render={(it, set, i) => (
            <>
              <TextField
                label="Figure"
                placeholder="120"
                value={it.value}
                onChange={(e) => {
                  set({ ...it, value: e.target.value })
                }}
                error={error(`stats.items.${String(i)}.value`)}
              />
              <TextField
                label="What it counts"
                placeholder="Orders this year"
                value={it.label}
                onChange={(e) => {
                  set({ ...it, label: e.target.value })
                }}
                error={error(`stats.items.${String(i)}.label`)}
              />
            </>
          )}
        />
      </Grid>
    )
  }
  if (b.text) {
    const t = b.text
    return (
      <LazyRichText
        label="Text"
        value={t.html}
        onChange={(html) => {
          onChange({ ...b, text: { html } })
        }}
        error={error('text.html')}
        onPicture={uploadPicture}
      />
    )
  }
  if (b.faq) {
    const f = b.faq
    return (
      <Grid>
        <Heading
          value={f.heading}
          onChange={(heading) => {
            onChange({ ...b, faq: { ...f, heading } })
          }}
          error={error('faq.heading')}
        />
        <Items
          name="question"
          items={f.items}
          error={error('faq.items')}
          onChange={(items) => {
            onChange({ ...b, faq: { ...f, items } })
          }}
          blank={{ question: '', answer: '' }}
          most={30}
          render={(it, set, i) => (
            <>
              <Wide>
                <TextField
                  label="Question"
                  value={it.question}
                  onChange={(e) => {
                    set({ ...it, question: e.target.value })
                  }}
                  error={error(`faq.items.${String(i)}.question`)}
                />
              </Wide>
              <Wide>
                <TextAreaField
                  label="Answer"
                  value={it.answer}
                  onChange={(e) => {
                    set({ ...it, answer: e.target.value })
                  }}
                  error={error(`faq.items.${String(i)}.answer`)}
                />
              </Wide>
            </>
          )}
        />
      </Grid>
    )
  }
  if (b.action) {
    const a = b.action
    return (
      <Grid>
        <Heading
          value={a.heading}
          onChange={(heading) => {
            onChange({ ...b, action: { ...a, heading } })
          }}
          error={error('action.heading')}
        />
        <TextAreaField
          label="Text"
          rows={2}
          value={a.text}
          onChange={(e) => {
            onChange({ ...b, action: { ...a, text: e.target.value } })
          }}
          error={error('action.text')}
        />
        <LinkFields
          name="Button"
          link={a.button}
          onChange={(button) => {
            onChange({ ...b, action: { ...a, button: button ?? { label: '', href: '' } } })
          }}
          error={(f) => error(`action.button.${f}`)}
        />
        <LinkFields
          name="Second button"
          link={a.secondary}
          onChange={(secondary) => {
            const { secondary: _old, ...rest } = a
            onChange({ ...b, action: secondary ? { ...rest, secondary } : rest })
          }}
          error={(f) => error(`action.secondary.${f}`)}
        />
      </Grid>
    )
  }
  if (b.callout) {
    const c = b.callout
    return (
      <Grid>
        <Wide>
          <Segments
            label="Tone"
            value={c.tone}
            onChange={(tone) => {
              onChange({ ...b, callout: { ...c, tone: tone as typeof c.tone } })
            }}
            options={[
              { value: 'info', label: 'For information' },
              { value: 'warning', label: 'A warning' },
            ]}
          />
        </Wide>
        <Wide>
          <TextField
            label="Title"
            hint="May be left empty"
            value={c.title}
            onChange={(e) => {
              onChange({ ...b, callout: { ...c, title: e.target.value } })
            }}
            error={error('callout.title')}
          />
        </Wide>
        <Wide>
          <TextAreaField
            label="Text"
            value={c.text}
            onChange={(e) => {
              onChange({ ...b, callout: { ...c, text: e.target.value } })
            }}
            error={error('callout.text')}
          />
        </Wide>
      </Grid>
    )
  }
  return <p className="text-fg-3">This kind of block cannot be edited here.</p>
}

const BLANK_CARD: NonNullable<Schema['HeroBlock']['card']> = {
  kicker: '',
  title: '',
  badge: '',
  points: [{ title: '', text: '' }],
}

/** The card of numbered points that can sit beside a hero's words. */
function CardFields({
  card,
  set,
  error,
}: {
  card: NonNullable<Schema['HeroBlock']['card']>
  set: (card: NonNullable<Schema['HeroBlock']['card']>) => void
  error: ErrorOf
}) {
  return (
    <>
      <TextField
        label="Card: small line"
        value={card.kicker}
        onChange={(e) => {
          set({ ...card, kicker: e.target.value })
        }}
        error={error('hero.card.kicker')}
      />
      <TextField
        label="Card: title"
        value={card.title}
        onChange={(e) => {
          set({ ...card, title: e.target.value })
        }}
        error={error('hero.card.title')}
      />
      <TextField
        label="Card: badge"
        hint="May be left empty"
        value={card.badge}
        onChange={(e) => {
          set({ ...card, badge: e.target.value })
        }}
        error={error('hero.card.badge')}
      />
      <Items
        name="point"
        items={card.points}
        error={error('hero.card.points')}
        onChange={(points) => {
          set({ ...card, points })
        }}
        blank={{ title: '', text: '' }}
        most={4}
        render={(it, setPoint, i) => (
          <>
            <TextField
              label="Title"
              value={it.title}
              onChange={(e) => {
                setPoint({ ...it, title: e.target.value })
              }}
              error={error(`hero.card.points.${String(i)}.title`)}
            />
            <TextField
              label="Text"
              value={it.text}
              onChange={(e) => {
                setPoint({ ...it, text: e.target.value })
              }}
              error={error(`hero.card.points.${String(i)}.text`)}
            />
          </>
        )}
      />
    </>
  )
}

const Grid = ({ children }: { children: ReactNode }) => (
  <div className="grid gap-4 sm:grid-cols-2">{children}</div>
)

const Wide = ({ children }: { children: ReactNode }) => (
  <div className="min-w-0 sm:col-span-2">{children}</div>
)

function Heading({
  value,
  onChange,
  error,
}: {
  value: string
  onChange: (v: string) => void
  error: string | undefined
}) {
  return (
    <TextField
      label="Heading"
      value={value}
      onChange={(e) => {
        onChange(e.target.value)
      }}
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
function Items<T>({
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
function PictureField({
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
