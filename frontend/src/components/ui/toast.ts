import { useSyncExternalStore } from 'react'

export interface ToastMessage {
  id: number
  text: string
  tone: 'success' | 'error'
}

let messages: readonly ToastMessage[] = []
let lastId = 0
const listeners = new Set<() => void>()

const set = (next: readonly ToastMessage[]): void => {
  messages = next
  listeners.forEach((l) => {
    l()
  })
}

export const dismiss = (id: number): void => {
  set(messages.filter((m) => m.id !== id))
}

/** Says something in the corner for a few seconds; longer for bad news. */
export const toast = (text: string, tone: ToastMessage['tone'] = 'success'): void => {
  const id = ++lastId
  set([...messages.filter((m) => m.text !== text), { id, text, tone }])
  setTimeout(dismiss, tone === 'error' ? 12_000 : 5000, id)
}

export const useToasts = (): readonly ToastMessage[] =>
  useSyncExternalStore(
    (onChange) => {
      listeners.add(onChange)
      return () => listeners.delete(onChange)
    },
    () => messages,
  )
