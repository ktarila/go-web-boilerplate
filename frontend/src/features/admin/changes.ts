const shown = (value: unknown): string => {
  if (value === null || value === undefined || value === '') return 'nothing'
  if (Array.isArray(value)) return value.length ? value.map(shown).join(', ') : 'nothing'
  if (typeof value === 'boolean') return value ? 'yes' : 'no'
  return typeof value === 'string' ? value : JSON.stringify(value)
}

export interface Change {
  name: string
  /** Null when there was nothing before, or what was noted is not a change. */
  before: string | null
  after: string
}

/** An audit entry's details, in words. */
export const changesIn = (changes: unknown): Change[] => {
  if (typeof changes !== 'object' || changes === null) return []
  return Object.entries(changes)
    .filter(([, v]) => v !== '')
    .map(([column, value]: [string, unknown]) => {
      const name = column.replaceAll('_', ' ')
      if (!Array.isArray(value) || value.length !== 2) {
        return { name, before: null, after: shown(value) }
      }
      const [before, after] = value as unknown[]
      if (before === '(hidden)') return { name, before: 'hidden', after: 'changed' }
      return { name, before: before === null ? null : shown(before), after: shown(after) }
    })
}

/** A few words on an entry: which things changed, or the one thing noted. */
export const overview = (changes: Change[]): string => {
  const changed = changes.filter((c) => c.before !== null)
  if (changed.length === 0 || changes.length === 1) {
    const [only] = changes
    if (changes.length !== 1 || !only) return ''
    return only.before === null ? `${only.name}: ${only.after}` : only.name
  }
  if (changed.length < changes.length) return '' // new: everything about it was set
  const more = changed.length - 3
  return (
    changed
      .slice(0, 3)
      .map((c) => c.name)
      .join(', ') + (more > 0 ? ` and ${String(more)} more` : '')
  )
}

/** What the audit log is about, by table. */
export const SUBJECTS: Record<string, string> = {
  users: 'User',
  settings: 'Setting',
  jobs: 'Job',
  emails: 'Email',
  tickets: 'Ticket',
  ticket_replies: 'Reply',
  cms_pages: 'Web page',
  cms_site: 'Header and footer',
  files: 'File',
}
