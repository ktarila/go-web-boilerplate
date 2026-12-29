import { problemFrom } from '@/api/problem'
import { send } from '@/auth/session'

/** Sends a file with the person's own sign-in. A refusal is thrown, as an ApiProblem. */
export const upload = async <T>(path: string, file: File): Promise<T> => {
  const form = new FormData()
  form.append('file', file)
  const url = new URL(path, window.location.origin)
  const response = await send(new Request(url, { method: 'POST', body: form }))
  if (!response.ok) throw await problemFrom(response)
  return (await response.json()) as T
}
