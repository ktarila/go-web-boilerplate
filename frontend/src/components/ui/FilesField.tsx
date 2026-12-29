import { useState } from 'react'
import { FileText, X } from 'lucide-react'
import { fieldError, message } from '@/api/query-client'
import { download } from '@/lib/download'
import { upload } from '@/lib/upload'
import { DropZone } from './DropZone'

/** A file that has been uploaded, as the server describes it. */
export interface Uploaded {
  id: string
  name: string
  contentType: string
  size: number
  createdAt: string
}

/**
 * The files of a record, in its form. Each is uploaded as it is chosen, and becomes the
 * record's when the form is saved. `onChange` is given a change to make to the files, not
 * the files, as other fields may be typed in while one uploads.
 */
export function FilesField({
  label,
  files,
  to,
  accept,
  what,
  most,
  error,
  onChange,
  onBusy,
}: {
  label: string
  files: Uploaded[]
  /** The address that takes one. */
  to: string
  /** What the browser offers to choose from. The server checks it again. */
  accept: string
  /** Said in the box: "Drop a PDF here". */
  what: string
  most: number
  error?: string | undefined
  onChange: (change: (files: Uploaded[]) => Uploaded[]) => void
  /** While one uploads, when the form is not to be saved. */
  onBusy: (busy: boolean) => void
}) {
  const [sending, setSending] = useState<File | null>(null)
  const [refused, setRefused] = useState('')
  const send = async (file: File) => {
    setSending(file)
    setRefused('')
    onBusy(true)
    try {
      const added = await upload<Uploaded>(to, file)
      onChange((all) => (most === 1 ? [added] : [...all, added]))
    } catch (problem) {
      setRefused(fieldError(problem, 'file') ?? message(problem))
    } finally {
      setSending(null)
      onBusy(false)
    }
  }
  return (
    <div role="group" aria-label={`${label}: files`} className="flex min-w-0 flex-col gap-1.5">
      <span aria-hidden className="text-[13px] font-semibold text-fg-2">
        {label}
      </span>
      {files.length > 0 && (
        <ul className="flex flex-col gap-1">
          {files.map((f) => (
            <li
              key={f.id}
              className="flex min-w-0 items-center gap-2 rounded-field bg-sunken py-1 pr-1 pl-3 text-sm"
            >
              <FileText className="size-4 shrink-0 text-fg-3" aria-hidden />
              <span className="min-w-0 flex-1 truncate">{f.name}</span>
              <button
                type="button"
                aria-label={`Remove ${f.name}`}
                onClick={() => {
                  onChange((all) => all.filter((x) => x.id !== f.id))
                }}
                className="flex size-9 shrink-0 items-center justify-center rounded-field text-fg-3 hover:text-fg"
              >
                <X className="size-4" aria-hidden />
              </button>
            </li>
          ))}
        </ul>
      )}
      {(files.length < most || most === 1) && (
        <DropZone
          label={label}
          accept={accept}
          what={what}
          file={sending}
          error={refused || error}
          disabled={sending !== null}
          onFile={(file) => {
            if (file) void send(file)
          }}
        />
      )}
      {files.length >= most && most > 1 && (
        <p className="text-xs text-fg-3">That is as many as it may have.</p>
      )}
    </div>
  )
}

/** The files of a record in a list, to download. `from` is the address they are under. */
export function FileLinks({ files, from }: { files: Uploaded[]; from: string }) {
  if (files.length === 0) return null
  return (
    <ul className="mt-1 flex flex-wrap gap-x-3 gap-y-1 text-[13px]">
      {files.map((f) => (
        <li key={f.id} className="max-w-full min-w-0">
          <button
            type="button"
            aria-label={`Download ${f.name}`}
            onClick={() => {
              void download(`${from}/${f.id}`, f.name)
            }}
            className="flex min-h-6 max-w-full items-center gap-1 text-accent-text hover:underline"
          >
            <FileText className="size-3.5 shrink-0" aria-hidden />
            <span className="truncate">{f.name}</span>
          </button>
        </li>
      ))}
    </ul>
  )
}
