import type { Schema } from '@/api/client'
import { fieldError, message } from '@/api/query-client'
import { toast } from '@/components/ui/toast'
import { upload } from '@/lib/upload'

/** Uploads a picture for a page, and gives its address. Says itself what went wrong. */
export const uploadPicture = async (file: File): Promise<string> => {
  try {
    return (await upload<Schema['UploadedPicture']>('/api/v1/cms/pictures', file)).address
  } catch (error) {
    toast(fieldError(error, 'file') ?? message(error), 'error')
    throw error
  }
}
