import { MOST } from '@/api/limits'
import { TextAreaField, TextField } from '@/components/ui/Field'
import { Segments } from '@/components/ui/Segments'
import type { Contents } from '@/features/site/block'
import type { FormOf } from './BlockForm'
import { Grid, Items, LinkFields, PictureField, Wide } from './blockFields'
import { boxes, within, type ErrorOf } from './boxes'

type Hero = Contents['hero']
type Card = NonNullable<Hero['card']>

const BLANK_CARD: Card = { kicker: '', title: '', badge: '', points: [{ title: '', text: '' }] }

export function HeroForm({ content: h, onChange, error }: FormOf<'hero'>) {
  const box = boxes(h, onChange, error)
  return (
    <Grid>
      <TextField label="Small line above" {...box('eyebrow')} />
      <TextField label="Heading" {...box('heading')} />
      <Wide>
        <TextAreaField label="Text" {...box('text')} />
      </Wide>
      <LinkFields
        name="First button"
        link={h.primary}
        onChange={(primary) => {
          onChange({ ...h, primary })
        }}
        error={(f) => error(`primary.${f}`)}
      />
      <LinkFields
        name="Second button"
        link={h.secondary}
        onChange={(secondary) => {
          onChange({ ...h, secondary })
        }}
        error={(f) => error(`secondary.${f}`)}
      />
      <Wide>
        <div className="flex flex-col gap-1.5">
          <span className="text-[13px] font-semibold text-fg-2">Beside the words</span>
          <Segments
            label="Beside the words"
            value={h.visual}
            onChange={(v) => {
              const visual = v as Hero['visual']
              onChange({ ...h, visual, ...(visual === 'card' && !h.card && { card: BLANK_CARD }) })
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
          onChange={(card) => {
            onChange({ ...h, card })
          }}
          error={(f) => error(`card.${f}`)}
        />
      )}
      {h.visual === 'picture' && (
        <>
          <PictureField
            address={h.picture}
            onChange={(picture) => {
              onChange({ ...h, picture })
            }}
            error={error('picture')}
          />
          <TextField
            label="What the picture shows"
            hint="Read out to people who cannot see it"
            {...box('alt')}
          />
        </>
      )}
    </Grid>
  )
}

/** The card of numbered points that can sit beside a hero's words. */
function CardFields({
  card,
  onChange,
  error,
}: {
  card: Card
  onChange: (card: Card) => void
  error: ErrorOf
}) {
  const box = boxes(card, onChange, error)
  return (
    <>
      <TextField label="Card: small line" {...box('kicker')} />
      <TextField label="Card: title" {...box('title')} />
      <TextField label="Card: badge" hint="May be left empty" {...box('badge')} />
      <Items
        name="point"
        items={card.points}
        error={error('points')}
        onChange={(points) => {
          onChange({ ...card, points })
        }}
        blank={{ title: '', text: '' }}
        most={MOST.HeroCard.points}
        render={(point, set, i) => {
          const of = boxes(point, set, within(error, 'points', i))
          return (
            <>
              <TextField label="Title" {...of('title')} />
              <TextField label="Text" {...of('text')} />
            </>
          )
        }}
      />
    </>
  )
}
