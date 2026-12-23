import { useSyncExternalStore } from 'react'

/** Light or dark: a class on <html>, remembered in this browser. */

const KEY = 'theme'

const isDark = (): boolean => document.documentElement.classList.contains('dark')

export const toggleTheme = (): void => {
  const dark = !isDark()
  document.documentElement.classList.toggle('dark', dark)
  try {
    // eslint-disable-next-line no-restricted-globals -- a preference, not a credential
    localStorage.setItem(KEY, dark ? 'dark' : 'light')
  } catch {
    // Storage is blocked: the choice lasts until the page closes.
  }
}

const subscribe = (onChange: () => void): (() => void) => {
  const observer = new MutationObserver(onChange)
  observer.observe(document.documentElement, { attributeFilter: ['class'] })
  return () => {
    observer.disconnect()
  }
}

export const useIsDark = (): boolean => useSyncExternalStore(subscribe, isDark)
