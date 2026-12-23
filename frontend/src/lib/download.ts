import { send } from '@/auth/session'
import { toast } from '@/components/ui/toast'

/** Fetches a file with the person's own sign-in, and saves it under its name. */
export const download = async (path: string, name: string): Promise<void> => {
  const response = await send(new Request(path))
  if (!response.ok) {
    toast(
      response.status === 422
        ? 'This link has expired. Ask for the spreadsheet again.'
        : 'The file could not be downloaded. Please try again.',
      'error',
    )
    return
  }
  const url = URL.createObjectURL(await response.blob())
  const link = document.createElement('a')
  link.href = url
  link.download = name
  document.body.append(link)
  link.click()
  link.remove()
  setTimeout(() => {
    URL.revokeObjectURL(url)
  }, 60_000)
}
