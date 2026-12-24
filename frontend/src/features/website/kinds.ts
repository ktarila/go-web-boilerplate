import {
  BarChart3,
  ListOrdered,
  ShieldCheck,
  CircleHelp,
  Info,
  LayoutGrid,
  Megaphone,
  PanelTop,
  Text,
  type LucideIcon,
} from 'lucide-react'
import type { Block, Contents, Kind } from '@/features/site/block'

interface Described<K extends Kind> {
  label: string
  about: string
  icon: LucideIcon
  /** One with nothing filled in. */
  blank: Contents[K]
}

/** Each kind of block, in the order they are offered. */
export const KINDS: { [K in Kind]: Described<K> } = {
  hero: {
    label: 'Hero',
    about: 'A large opening, with buttons',
    icon: PanelTop,
    blank: { eyebrow: '', heading: '', text: '', visual: 'none', picture: '', alt: '' },
  },
  text: {
    label: 'Text',
    about: 'Written text, or pasted from Word',
    icon: Text,
    blank: { html: '' },
  },
  proof: {
    label: 'Reassurances',
    about: 'A strip of three short points',
    icon: ShieldCheck,
    blank: { items: [{ icon: 'file', title: '', text: '' }] },
  },
  steps: {
    label: 'Steps',
    about: 'Numbered steps, each a card',
    icon: ListOrdered,
    blank: { heading: '', text: '', items: [{ label: '', title: '', text: '' }] },
  },
  features: {
    label: 'Points',
    about: 'Short points, each with an icon',
    icon: LayoutGrid,
    blank: { heading: '', text: '', items: [{ icon: 'eye', title: '', text: '' }] },
  },
  stats: {
    label: 'Figures',
    about: 'A row of numbers',
    icon: BarChart3,
    blank: { heading: '', items: [{ value: '', label: '' }] },
  },
  faq: {
    label: 'Questions',
    about: 'Questions and answers',
    icon: CircleHelp,
    blank: { heading: 'Questions', items: [{ question: '', answer: '' }] },
  },
  action: {
    label: 'Call to action',
    about: 'A band asking for one thing',
    icon: Megaphone,
    blank: { heading: '', text: '', button: { label: '', href: '' } },
  },
  callout: {
    label: 'Note',
    about: 'A short note set apart',
    icon: Info,
    blank: { tone: 'info', title: '', text: '' },
  },
}

/** The kinds, in that order. */
export const OFFERED = Object.keys(KINDS) as Kind[]

/** What to call a block; one newer than this version of the app has no name here. */
export const kindOf = (kind: Kind): Pick<Described<Kind>, 'label' | 'about' | 'icon'> =>
  (KINDS as Partial<typeof KINDS>)[kind] ?? { label: 'Block', about: '', icon: Text }

/** A new block of a kind. The server gives it its id. */
export const blank = (kind: Kind): Block => ({
  id: crypto.randomUUID(),
  type: kind,
  anchor: '',
  [kind]: KINDS[kind].blank,
})
