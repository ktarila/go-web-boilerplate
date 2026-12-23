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
import { send } from '@/auth/session'
import type { Schema } from '@/api/client'
import { problemFrom } from '@/api/problem'
import { toast } from '@/components/ui/toast'
import type { Block } from '@/features/site/Blocks'

export type Kind = Block['type']

/** Each kind of block, in the order they are offered. */
export const KINDS: { kind: Kind; label: string; about: string; icon: LucideIcon }[] = [
  { kind: 'hero', label: 'Hero', about: 'A large opening, with buttons', icon: PanelTop },
  { kind: 'text', label: 'Text', about: 'Written text, or pasted from Word', icon: Text },
  {
    kind: 'proof',
    label: 'Reassurances',
    about: 'A strip of three short points',
    icon: ShieldCheck,
  },
  { kind: 'steps', label: 'Steps', about: 'Numbered steps, each a card', icon: ListOrdered },
  { kind: 'features', label: 'Points', about: 'Short points, each with an icon', icon: LayoutGrid },
  { kind: 'stats', label: 'Figures', about: 'A row of numbers', icon: BarChart3 },
  { kind: 'faq', label: 'Questions', about: 'Questions and answers', icon: CircleHelp },
  {
    kind: 'action',
    label: 'Call to action',
    about: 'A band asking for one thing',
    icon: Megaphone,
  },
  { kind: 'callout', label: 'Note', about: 'A short note set apart', icon: Info },
]

const TEXT = { kind: 'text', label: 'Text', about: '', icon: Text } as const

export const kindOf = (kind: Kind): (typeof KINDS)[number] =>
  KINDS.find((k) => k.kind === kind) ?? TEXT

/** A new block of a kind, with nothing filled in. The server gives it its id. */
export const blank = (kind: Kind): Block => {
  const id = crypto.randomUUID()
  switch (kind) {
    case 'hero':
      return {
        id,
        type: kind,
        anchor: '',
        hero: { eyebrow: '', heading: '', text: '', visual: 'none', picture: '', alt: '' },
      }
    case 'proof':
      return {
        id,
        type: kind,
        anchor: '',
        proof: { items: [{ icon: 'file', title: '', text: '' }] },
      }
    case 'steps':
      return {
        id,
        type: kind,
        anchor: '',
        steps: { heading: '', text: '', items: [{ label: '', title: '', text: '' }] },
      }
    case 'features':
      return {
        id,
        type: kind,
        anchor: '',
        features: { heading: '', text: '', items: [{ icon: 'eye', title: '', text: '' }] },
      }
    case 'stats':
      return {
        id,
        type: kind,
        anchor: '',
        stats: { heading: '', items: [{ value: '', label: '' }] },
      }
    case 'text':
      return { id, type: kind, anchor: '', text: { html: '' } }
    case 'faq':
      return {
        id,
        type: kind,
        anchor: '',
        faq: { heading: 'Questions', items: [{ question: '', answer: '' }] },
      }
    case 'action':
      return {
        id,
        type: kind,
        anchor: '',
        action: { heading: '', text: '', button: { label: '', href: '' } },
      }
    case 'callout':
      return { id, type: kind, anchor: '', callout: { tone: 'info', title: '', text: '' } }
  }
}

/** Uploads a picture for a page, and gives its address. Says itself what went wrong. */
export const uploadPicture = async (file: File): Promise<string> => {
  const form = new FormData()
  form.append('file', file)
  const response = await send(
    new Request(new URL('/api/v1/cms/pictures', window.location.origin), {
      method: 'POST',
      body: form,
    }),
  )
  if (!response.ok) {
    const problem = await problemFrom(response)
    toast(problem.fields.file ?? problem.message, 'error')
    throw problem
  }
  const uploaded = (await response.json()) as Schema['UploadedPicture']
  return uploaded.address
}
