import type { ComponentType } from 'react'
import { MOST } from '@/api/limits'
import { LazyRichText } from '@/components/editor/LazyRichText'
import { TextAreaField, TextField } from '@/components/ui/Field'
import { Segments } from '@/components/ui/Segments'
import { contentOf, type Block, type Contents, type Kind } from '@/features/site/block'
import { Grid, IconField, Items, LinkFields, Wide } from './blockFields'
import { boxes, within, type ErrorOf } from './boxes'
import { HeroForm } from './HeroForm'
import { uploadPicture } from './uploadPicture'

/** What the form for a kind of block is given: what the block holds, and no more. */
export interface FormOf<K extends Kind> {
  content: Contents[K]
  onChange: (content: Contents[K]) => void
  error: ErrorOf
}

/** The boxes for each kind of block. */
const FORMS: { [K in Kind]: ComponentType<FormOf<K>> } = {
  hero: HeroForm,
  text: TextForm,
  proof: ProofForm,
  steps: StepsForm,
  features: FeaturesForm,
  stats: StatsForm,
  faq: FaqForm,
  action: ActionForm,
  callout: CalloutForm,
}

/** The boxes for one block, by its kind, and the anchor links may reach it by. */
export function BlockForm({
  block: b,
  onChange,
  error,
}: {
  block: Block
  onChange: (block: Block) => void
  error: ErrorOf
}) {
  const Form = FORMS[b.type] as ComponentType<FormOf<Kind>> | undefined
  const content = contentOf(b)
  return (
    <div className="flex flex-col gap-4">
      {Form && content ? (
        <Form
          content={content}
          onChange={(next) => {
            onChange({ ...b, [b.type]: next })
          }}
          error={(field) => error(`${b.type}.${field}`)}
        />
      ) : (
        <p className="text-fg-3">This kind of block cannot be edited here.</p>
      )}
      <TextField
        label="Anchor"
        hint="Optional. A link to /#overview jumps to the block whose anchor is overview."
        placeholder="how-it-works"
        {...boxes(b, onChange, error)('anchor')}
      />
    </div>
  )
}

function TextForm({ content, onChange, error }: FormOf<'text'>) {
  return (
    <LazyRichText
      label="Text"
      value={content.html}
      onChange={(html) => {
        onChange({ html })
      }}
      error={error('html')}
      onPicture={uploadPicture}
    />
  )
}

function ProofForm({ content, onChange, error }: FormOf<'proof'>) {
  return (
    <Grid>
      <Items
        name="reassurance"
        items={content.items}
        error={error('items')}
        onChange={(items) => {
          onChange({ items })
        }}
        blank={{ icon: 'file' as const, title: '', text: '' }}
        most={MOST.ProofBlock.items}
        render={(point, set, i) => (
          <PointFields point={point} onChange={set} error={within(error, 'items', i)} />
        )}
      />
    </Grid>
  )
}

function StepsForm({ content, onChange, error }: FormOf<'steps'>) {
  const box = boxes(content, onChange, error)
  return (
    <Grid>
      <TextField label="Heading" {...box('heading')} />
      <TextAreaField label="Text" rows={2} {...box('text')} />
      <Items
        name="step"
        items={content.items}
        error={error('items')}
        onChange={(items) => {
          onChange({ ...content, items })
        }}
        blank={{ label: '', title: '', text: '' }}
        most={MOST.StepsBlock.items}
        render={(step, set, i) => {
          const of = boxes(step, set, within(error, 'items', i))
          return (
            <>
              <TextField
                label="Small word after the number"
                placeholder="Register"
                {...of('label')}
              />
              <TextField label="Title" {...of('title')} />
              <Wide>
                <TextAreaField label="Text" rows={2} {...of('text')} />
              </Wide>
            </>
          )
        }}
      />
    </Grid>
  )
}

function FeaturesForm({ content, onChange, error }: FormOf<'features'>) {
  const box = boxes(content, onChange, error)
  return (
    <Grid>
      <TextField label="Heading" {...box('heading')} />
      <TextAreaField label="Text" rows={2} {...box('text')} />
      <Items
        name="point"
        items={content.items}
        error={error('items')}
        onChange={(items) => {
          onChange({ ...content, items })
        }}
        blank={{ icon: 'eye' as const, title: '', text: '' }}
        most={MOST.FeaturesBlock.items}
        render={(point, set, i) => (
          <PointFields long point={point} onChange={set} error={within(error, 'items', i)} />
        )}
      />
    </Grid>
  )
}

type Point = Contents['features']['items'][number]

/** A short point with an icon, for the kinds that list them. */
function PointFields({
  point,
  onChange,
  error,
  long,
}: {
  point: Point
  onChange: (point: Point) => void
  error: ErrorOf
  long?: boolean
}) {
  const box = boxes(point, onChange, error)
  return (
    <>
      <IconField
        value={point.icon}
        onChange={(icon) => {
          onChange({ ...point, icon })
        }}
        error={error('icon')}
      />
      <TextField label="Title" {...box('title')} />
      <Wide>
        {long ? (
          <TextAreaField label="Text" rows={2} {...box('text')} />
        ) : (
          <TextField label="Text" {...box('text')} />
        )}
      </Wide>
    </>
  )
}

function StatsForm({ content, onChange, error }: FormOf<'stats'>) {
  return (
    <Grid>
      <Wide>
        <TextField
          label="Heading"
          hint="May be left empty"
          {...boxes(content, onChange, error)('heading')}
        />
      </Wide>
      <Items
        name="figure"
        items={content.items}
        error={error('items')}
        onChange={(items) => {
          onChange({ ...content, items })
        }}
        blank={{ value: '', label: '' }}
        most={MOST.StatsBlock.items}
        render={(figure, set, i) => {
          const of = boxes(figure, set, within(error, 'items', i))
          return (
            <>
              <TextField label="Figure" placeholder="120" {...of('value')} />
              <TextField label="What it counts" placeholder="Orders this year" {...of('label')} />
            </>
          )
        }}
      />
    </Grid>
  )
}

function FaqForm({ content, onChange, error }: FormOf<'faq'>) {
  return (
    <Grid>
      <TextField label="Heading" {...boxes(content, onChange, error)('heading')} />
      <Items
        name="question"
        items={content.items}
        error={error('items')}
        onChange={(items) => {
          onChange({ ...content, items })
        }}
        blank={{ question: '', answer: '' }}
        most={MOST.FAQBlock.items}
        render={(question, set, i) => {
          const of = boxes(question, set, within(error, 'items', i))
          return (
            <>
              <Wide>
                <TextField label="Question" {...of('question')} />
              </Wide>
              <Wide>
                <TextAreaField label="Answer" {...of('answer')} />
              </Wide>
            </>
          )
        }}
      />
    </Grid>
  )
}

function ActionForm({ content, onChange, error }: FormOf<'action'>) {
  const box = boxes(content, onChange, error)
  return (
    <Grid>
      <TextField label="Heading" {...box('heading')} />
      <TextAreaField label="Text" rows={2} {...box('text')} />
      <LinkFields
        name="Button"
        link={content.button}
        onChange={(button) => {
          onChange({ ...content, button: button ?? { label: '', href: '' } })
        }}
        error={(f) => error(`button.${f}`)}
      />
      <LinkFields
        name="Second button"
        link={content.secondary}
        onChange={(secondary) => {
          const { secondary: _old, ...rest } = content
          onChange(secondary ? { ...rest, secondary } : rest)
        }}
        error={(f) => error(`secondary.${f}`)}
      />
    </Grid>
  )
}

function CalloutForm({ content, onChange, error }: FormOf<'callout'>) {
  const box = boxes(content, onChange, error)
  return (
    <Grid>
      <Wide>
        <Segments
          label="Tone"
          value={content.tone}
          onChange={(tone) => {
            onChange({ ...content, tone: tone as typeof content.tone })
          }}
          options={[
            { value: 'info', label: 'For information' },
            { value: 'warning', label: 'A warning' },
          ]}
        />
      </Wide>
      <Wide>
        <TextField label="Title" hint="May be left empty" {...box('title')} />
      </Wide>
      <Wide>
        <TextAreaField label="Text" {...box('text')} />
      </Wide>
    </Grid>
  )
}
