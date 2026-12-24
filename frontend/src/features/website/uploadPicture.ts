import { send } from '@/auth/session'
import type { Schema } from '@/api/client'
import { problemFrom } from '@/api/problem'
import { toast } from '@/components/ui/toast'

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
