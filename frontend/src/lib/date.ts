/** Times are shown in the reader's own time zone, whatever the server's. */
const LOCALE = 'en-GB'
const day = { day: 'numeric', month: 'short', year: 'numeric' } as const

const formats = {
  both: new Intl.DateTimeFormat(LOCALE, { ...day, hour: '2-digit', minute: '2-digit' }),
  day: new Intl.DateTimeFormat(LOCALE, day),
  // A day alone, such as 2026-12-31, is that day everywhere.
  plain: new Intl.DateTimeFormat(LOCALE, { ...day, timeZone: 'UTC' }),
  long: new Intl.DateTimeFormat(LOCALE, { weekday: 'long', day: 'numeric', month: 'long' }),
}

export const when = (at: string | null): string => (at ? formats.both.format(new Date(at)) : '')

export const dayOf = (at: string): string =>
  (at.length === 10 ? formats.plain : formats.day).format(new Date(at))

/** Today, such as Friday 11 December. */
export const today = (): string => formats.long.format(new Date())

export const greeting = (): string => {
  const hour = new Date().getHours()
  return hour < 12 ? 'Good morning' : hour < 17 ? 'Good afternoon' : 'Good evening'
}
