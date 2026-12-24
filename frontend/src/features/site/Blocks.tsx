import { useEffect, type ComponentType, type ReactNode } from 'react'
import {
  ArrowRight,
  Award,
  Clock,
  Contrast,
  Eye,
  FileText,
  Info,
  Mail,
  Megaphone,
  Plus,
  Scale,
  ShieldCheck,
  TriangleAlert,
  Users,
  type LucideIcon,
} from 'lucide-react'
import { Link, useLocation } from 'react-router'
import type { Schema } from '@/api/client'
import { Shapes } from '@/components/ui/Shapes'
import { cn } from '@/lib/cn'
import { CONTAINER, Container } from '@/components/layout/Container'
import { contentOf, type Block, type Contents, type Kind } from './block'
import { useSiteLink } from './site'

export type SiteLink = Schema['SiteLink']
export type PageContent = Schema['PageContent']

export const ICONS: Record<Schema['Feature']['icon'], LucideIcon> = {
  eye: Eye,
  shield: ShieldCheck,
  file: FileText,
  contrast: Contrast,
  clock: Clock,
  users: Users,
  scale: Scale,
  megaphone: Megaphone,
  award: Award,
  mail: Mail,
}

/** A page of the website. Its title is the first heading, unless it opens with a hero. */
export function PageView({ content }: { content: PageContent }) {
  const heroFirst = content.blocks[0]?.type === 'hero'
  const { hash } = useLocation()
  // A link to /#overview scrolls to the block with that anchor, once the page has drawn.
  useEffect(() => {
    if (hash) document.getElementById(hash.slice(1))?.scrollIntoView({ block: 'start' })
  }, [hash])
  // A hero that opens the page runs edge to edge under the header; the rest keeps to the container.
  const [first, ...rest] = content.blocks
  const bleed = first?.hero ? { block: first, hero: first.hero } : null
  const body = bleed ? rest : content.blocks
  const one = (b: Block, i: number) => (
    <div key={b.id} id={b.anchor || undefined} className="scroll-mt-24 empty:hidden">
      <BlockView block={b} first={!bleed && i === 0} />
    </div>
  )
  return (
    <>
      {bleed && (
        <div id={bleed.block.anchor || undefined}>
          <Hero {...bleed.hero} title bleed />
        </div>
      )}
      <Container className="flex flex-col gap-12 sm:gap-16 sm:py-12">
        {!heroFirst && <h1 className="text-4xl font-semibold sm:text-5xl">{content.title}</h1>}
        {body.map(one)}
      </Container>
    </>
  )
}

interface View<K extends Kind> {
  content: Contents[K]
  /** It opens the page, so its heading is the page's title. */
  first: boolean
}

/** How each kind of block looks. */
const VIEWS: { [K in Kind]: ComponentType<View<K>> } = {
  hero: ({ content, first }) => <Hero {...content} title={first} />,
  proof: Proof,
  steps: Steps,
  features: Features,
  stats: Stats,
  text: Text,
  faq: Faq,
  action: Action,
  callout: Callout,
}

function BlockView({ block, first }: { block: Block; first: boolean }) {
  // The page may be newer than this version of the app, with a kind it does not know.
  const Shown = VIEWS[block.type] as ComponentType<View<Kind>> | undefined
  const content = contentOf(block)
  return Shown && content ? <Shown content={content} first={first} /> : null
}

function Proof({ content: c }: View<'proof'>) {
  return (
    <ul className="grid gap-px overflow-hidden rounded-card sm:auto-cols-fr sm:grid-flow-col">
      {c.items.map((p) => {
        const Icon = ICONS[p.icon]
        return (
          <li key={p.title} className="flex items-start gap-3.5 bg-surface p-5">
            <Icon className="mt-0.5 size-5 shrink-0 text-accent-text" aria-hidden />
            <div className="min-w-0">
              <strong className="block font-semibold">{p.title}</strong>
              <span className="block text-[13px] text-fg-2">{p.text}</span>
            </div>
          </li>
        )
      })}
    </ul>
  )
}

function Steps({ content: c }: View<'steps'>) {
  return (
    <Section heading={c.heading} text={c.text}>
      <ol className="grid gap-2 md:grid-cols-3">
        {c.items.map((st, i) => (
          <li
            key={st.title}
            className={cn('flex flex-col rounded-card p-6 text-on-bright', bright(i))}
          >
            <span className="flex items-baseline gap-2">
              <span className="text-4xl font-semibold">{i + 1}</span>
              {st.label && <span className="text-[13px] font-semibold">{st.label}</span>}
            </span>
            <h3 className="mt-6 text-lg leading-snug font-semibold">{st.title}</h3>
            <p className="mt-2 text-[15px]">{st.text}</p>
          </li>
        ))}
      </ol>
    </Section>
  )
}

function Features({ content: c }: View<'features'>) {
  return (
    <Section heading={c.heading} text={c.text}>
      <ul className="grid gap-x-10 gap-y-8 sm:grid-cols-2 lg:grid-cols-3">
        {c.items.map((f) => {
          const Icon = ICONS[f.icon]
          return (
            <li key={f.title} className="border-t-2 border-ink pt-4">
              <Icon className="size-5 text-accent-text" aria-hidden />
              <h3 className="mt-3 text-[17px] font-semibold">{f.title}</h3>
              <p className="mt-1 text-[15px] text-fg-2">{f.text}</p>
            </li>
          )
        })}
      </ul>
    </Section>
  )
}

function Stats({ content: c }: View<'stats'>) {
  return (
    <Section heading={c.heading}>
      <dl className="grid grid-cols-2 gap-2 lg:grid-cols-4">
        {c.items.map((s, i) => (
          <div
            key={s.label}
            className={cn('flex flex-col-reverse rounded-card p-5 text-on-bright', bright(i))}
          >
            <dt className="mt-1 text-[15px]">{s.label}</dt>
            <dd className="text-4xl leading-tight font-semibold">{s.value}</dd>
          </div>
        ))}
      </dl>
    </Section>
  )
}

function Text({ content: c }: View<'text'>) {
  return (
    // Cleaned by the server before it was saved.
    <div
      className="rich mx-auto w-full max-w-3xl rounded-card bg-surface p-6 sm:p-10"
      dangerouslySetInnerHTML={{ __html: c.html }}
    />
  )
}

function Faq({ content: c }: View<'faq'>) {
  return (
    <Section heading={c.heading}>
      <div className="flex max-w-3xl flex-col gap-1">
        {c.items.map((q) => (
          <details key={q.question} className="group rounded-field bg-surface">
            <summary className="flex cursor-pointer list-none items-center justify-between gap-4 rounded-field px-5 py-4 text-base font-semibold hover:text-accent-text [&::-webkit-details-marker]:hidden">
              {q.question}
              <Plus
                className="size-5 shrink-0 text-accent-text transition-transform group-open:rotate-45"
                aria-hidden
              />
            </summary>
            <p className="px-5 pb-5 text-[15px] whitespace-pre-line text-fg-2">{q.answer}</p>
          </details>
        ))}
      </div>
    </Section>
  )
}

function Action({ content: c }: View<'action'>) {
  return (
    <section className="flex flex-wrap items-center justify-between gap-6 rounded-card bg-cobalt px-6 py-10 text-on-cobalt sm:px-10">
      <div className="max-w-2xl">
        <h2 className="text-2xl font-semibold sm:text-[28px]">{c.heading}</h2>
        {c.text && <p className="mt-2 text-[15px]">{c.text}</p>}
      </div>
      <div className="flex flex-wrap items-center gap-3">
        <SiteButton link={c.button} on="cobalt" />
        {c.secondary && <SiteButton link={c.secondary} on="cobalt" quiet />}
      </div>
    </section>
  )
}

function Callout({ content: c }: View<'callout'>) {
  const warning = c.tone === 'warning'
  const Icon = warning ? TriangleAlert : Info
  return (
    <aside
      className={cn(
        'mx-auto flex w-full max-w-3xl gap-4 rounded-card border-l-4 border-current p-5 sm:p-6',
        warning ? 'bg-warn-soft text-warn-text' : 'bg-info-soft text-info-text',
      )}
    >
      <Icon className="mt-0.5 size-5 shrink-0" aria-hidden />
      <div className="min-w-0">
        {c.title && <h2 className="font-semibold">{c.title}</h2>}
        <p className="text-[15px] whitespace-pre-line">{c.text}</p>
      </div>
    </aside>
  )
}

/** The bright blocks, in turn. */
const bright = (i: number): string =>
  ['bg-marigold', 'bg-mint', 'bg-coral', 'bg-sky'][i % 4] ?? 'bg-marigold'

function Section({
  heading,
  text,
  children,
}: {
  heading: string
  text?: string
  children: ReactNode
}) {
  return (
    <section>
      {heading && (
        <h2 className="text-2xl font-semibold sm:text-[32px] sm:leading-tight">{heading}</h2>
      )}
      {text && <p className="mt-2 max-w-3xl text-[17px] text-fg-2">{text}</p>}
      <div className={cn((heading || text) && 'mt-6')}>{children}</div>
    </section>
  )
}

function Hero({
  eyebrow,
  heading,
  text,
  primary,
  secondary,
  visual,
  picture,
  alt,
  card,
  title,
  bleed,
}: Schema['HeroBlock'] & { title: boolean; bleed?: boolean }) {
  const Heading = title ? 'h1' : 'h2'
  return (
    <div
      className={cn(
        'bg-panel text-on-panel',
        bleed ? 'py-12 sm:py-20' : 'rounded-card p-6 sm:p-12',
      )}
    >
      <div
        className={cn(
          'grid items-center gap-10 lg:grid-cols-[1fr_auto] lg:gap-16',
          bleed && CONTAINER,
        )}
      >
        <div className="max-w-2xl">
          {eyebrow && <p className="mb-3 text-[15px] font-medium text-marigold">{eyebrow}</p>}
          <Heading className="text-4xl leading-[1.08] font-semibold text-balance sm:text-[56px]">
            {heading}
          </Heading>
          {text && <p className="mt-5 text-[17px] leading-relaxed text-panel-muted">{text}</p>}
          {(primary ?? secondary) && (
            <div className="mt-8 flex flex-wrap gap-3">
              {primary && <SiteButton link={primary} on="panel" />}
              {secondary && <SiteButton link={secondary} on="panel" quiet />}
            </div>
          )}
        </div>
        {visual === 'none' && <Shapes className="w-96 max-lg:hidden" />}
        {visual === 'card' && card && <HeroCard {...card} />}
        {visual === 'picture' && picture && (
          <img
            src={picture}
            alt={alt}
            className="max-h-96 w-full rounded-card object-cover lg:w-md"
          />
        )}
      </div>
    </div>
  )
}

/** The card of numbered points beside a hero's words. */
function HeroCard({ kicker, title, badge, points }: NonNullable<Schema['HeroBlock']['card']>) {
  return (
    <div className="w-full overflow-hidden rounded-card bg-panel-2 lg:w-md">
      <div className="p-5">
        {kicker && <p className="text-[13px] text-panel-muted">{kicker}</p>}
        <p className="flex flex-wrap items-center justify-between gap-x-3 gap-y-2">
          <span className="text-xl font-semibold">{title}</span>
          {badge && (
            <span className="rounded-field bg-mint px-2 py-0.5 text-xs font-semibold text-on-bright">
              {badge}
            </span>
          )}
        </p>
      </div>
      <ol>
        {points.map((p, i) => (
          <li key={p.title} className="flex items-stretch border-t-2 border-panel">
            <span
              aria-hidden
              className={cn(
                'flex w-14 shrink-0 items-center justify-center text-xl font-semibold text-on-bright',
                bright(i),
              )}
            >
              {i + 1}
            </span>
            <span className="min-w-0 px-4 py-3.5">
              <span className="block font-semibold">{p.title}</span>
              {p.text && <span className="block text-[13px] text-panel-muted">{p.text}</span>}
            </span>
          </li>
        ))}
      </ol>
    </div>
  )
}

const BUTTONS = {
  panel: {
    loud: 'bg-marigold text-on-bright hover:bg-on-panel',
    quiet: 'border border-panel-muted text-on-panel hover:bg-panel-2',
  },
  cobalt: {
    loud: 'bg-on-cobalt text-on-bright hover:bg-marigold',
    quiet: 'border border-on-cobalt text-on-cobalt hover:bg-panel',
  },
}

/** A link styled as a button, on one of the solid grounds. */
function SiteButton({
  link,
  on,
  quiet,
}: {
  link: SiteLink
  on: keyof typeof BUTTONS
  quiet?: boolean
}) {
  return (
    <SiteAnchor
      link={link}
      className={cn(
        'inline-flex h-11 items-center gap-2 rounded-field px-5 font-semibold transition-colors focus-visible:outline-on-panel',
        BUTTONS[on][quiet ? 'quiet' : 'loud'],
      )}
    >
      {!quiet && <ArrowRight className="size-4" aria-hidden />}
    </SiteAnchor>
  )
}

/** A link from the website's content: within the site, or out of it. */
export function SiteAnchor({
  link,
  className,
  children,
}: {
  link: SiteLink
  className?: string
  /** What follows the label. */
  children?: ReactNode
}) {
  const { label, href } = useSiteLink(link)
  return href.startsWith('/') ? (
    <Link to={href} className={className}>
      {label}
      {children}
    </Link>
  ) : (
    <a href={href} className={className} rel="noopener noreferrer">
      {label}
      {children}
    </a>
  )
}
