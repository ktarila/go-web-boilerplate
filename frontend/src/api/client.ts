import createClient from 'openapi-fetch'
import { send } from '@/auth/session'
import type { components, paths } from './schema'
import { problemFrom } from './problem'

/** The types of what the API sends: Schema['User']. */
export type Schema = components['schemas']

/**
 * The API, typed from its own description (`make openapi`). A failed call
 * throws an ApiProblem, so React Query owns the error.
 */
export const api = createClient<paths>({
  baseUrl: window.location.origin,
  fetch: send,
})

api.use({
  async onResponse({ response }) {
    if (!response.ok) throw await problemFrom(response)
  },
})

/** The body of a call that has one. */
export const body = async <T>(call: Promise<{ data?: T }>): Promise<T> => {
  const { data } = await call
  if (data === undefined) throw new Error('The server sent nothing back.')
  return data
}
