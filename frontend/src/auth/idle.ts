import { useEffect } from 'react'
import { timeOut } from './session'

/** As long as the cookie lasts: `idle` in internal/users/session.go. */
export const IDLE_MS = 30 * 60_000

const KEY = 'last-active'
const INPUT = ['pointerdown', 'pointermove', 'keydown', 'wheel'] as const

/** When this tab last saw someone, should storage be blocked. */
let here = 0

/** When someone last used the app, in any tab. */
const lastActive = (): number => {
  try {
    // eslint-disable-next-line no-restricted-globals -- a time, not a credential
    return Math.max(here, Number(localStorage.getItem(KEY)) || 0)
  } catch {
    return here
  }
}

const active = (): void => {
  here = Date.now()
  try {
    // eslint-disable-next-line no-restricted-globals
    localStorage.setItem(KEY, String(here))
  } catch {
    // Storage is blocked: each tab counts for itself.
  }
}

/**
 * Signs out someone who has not touched the app for half an hour. The cookie's
 * own end is not enough: live updates renew it for as long as a tab is open.
 */
export const watchIdle = (): (() => void) => {
  active() // opening the app is using it
  const check = (): boolean => {
    if (Date.now() - lastActive() < IDLE_MS) return false
    void timeOut()
    return true
  }
  // Checked first: a computer waking up must not count as never having slept.
  const onInput = (): void => {
    if (Date.now() - here >= 5000 && !check()) active()
  }
  const timer = setInterval(check, 15_000)
  for (const name of INPUT) window.addEventListener(name, onInput, { capture: true, passive: true })
  return () => {
    clearInterval(timer)
    for (const name of INPUT) window.removeEventListener(name, onInput, { capture: true })
  }
}

export const useIdle = (): void => {
  useEffect(watchIdle, [])
}
