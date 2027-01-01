import type { Kept } from './traces'

const KEY = 'toolbar-requests'

/* eslint-disable no-restricted-globals -- what the toolbar shows, which has no secrets in it */
/** The requests in this tab's own storage, which is gone once the tab is closed. */
export const inTab: Kept = {
  read: () => {
    try {
      const all: unknown = JSON.parse(sessionStorage.getItem(KEY) ?? '[]')
      return Array.isArray(all) ? (all as ReturnType<Kept['read']>) : []
    } catch {
      return []
    }
  },
  write: (mine) => {
    try {
      sessionStorage.setItem(KEY, JSON.stringify(mine))
    } catch {
      // There is no room, or storage is blocked: a reload starts again.
    }
  },
}
/* eslint-enable no-restricted-globals */
