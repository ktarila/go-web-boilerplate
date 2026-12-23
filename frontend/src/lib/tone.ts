/** The colours of the icons that do something to a row. Everywhere else icons are grey. */
export type Tone = 'green' | 'blue' | 'gold' | 'red' | 'gray'

export const ICON: Record<Tone, string> = {
  green: 'text-ok',
  blue: 'text-accent-text',
  gold: 'text-warn',
  red: 'text-danger',
  gray: 'text-fg-3',
}
