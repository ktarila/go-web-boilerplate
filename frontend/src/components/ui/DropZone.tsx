import { useId, useState } from 'react'
import { FileText, Upload } from 'lucide-react'
import { cn } from '@/lib/cn'

/** Whether a file is one of what `accept` allows: types, such as image/*, or extensions. */
const allowed = (file: File, accept: string): boolean =>
  accept
    .split(',')
    .map((a) => a.trim().toLowerCase())
    .filter(Boolean)
    .some((a) =>
      a.endsWith('/*')
        ? file.type.startsWith(a.slice(0, -1))
        : a.startsWith('.')
          ? file.name.toLowerCase().endsWith(a)
          : file.type === a,
    )

/**
 * A place to drop a file, or to click to choose one. It is a label around a
 * real file input, so the keyboard and screen readers work as they do for one.
 */
export function DropZone({
  label,
  accept,
  file,
  onFile,
  what = 'a PDF or a picture',
  error,
  disabled,
}: {
  label: string
  accept: string
  file: File | null
  onFile: (file: File | null) => void
  /** Said in the box: "Drop a PDF or a picture here". */
  what?: string
  error?: string | undefined
  disabled?: boolean
}) {
  const [over, setOver] = useState(false)
  const [refused, setRefused] = useState('')
  const hint = useId()
  const take = (list: FileList | null) => {
    const first = list?.[0]
    if (!first) return
    if (!allowed(first, accept)) {
      setRefused(`${first.name} is not ${what}.`)
      return
    }
    setRefused('')
    onFile(first)
  }
  const problem = refused || error
  return (
    <div className="flex min-w-0 flex-col gap-1">
      <div
        role="presentation"
        onDragOver={(e) => {
          e.preventDefault()
          setOver(true)
        }}
        onDragLeave={() => {
          setOver(false)
        }}
        onDrop={(e) => {
          e.preventDefault()
          setOver(false)
          take(e.dataTransfer.files)
        }}
      >
        <label
          className={cn(
            'flex min-h-20 cursor-pointer items-center gap-3 rounded-block border border-dashed border-line-strong px-4 py-3 text-sm transition-colors focus-within:outline-2 focus-within:outline-offset-2 focus-within:outline-accent-text',
            over ? 'border-accent-text bg-accent-soft' : 'bg-sunken/50 hover:bg-sunken',
            disabled && 'pointer-events-none opacity-50',
          )}
        >
          {file ? (
            <FileText className="size-5 shrink-0 text-accent-text" aria-hidden />
          ) : (
            <Upload className="size-5 shrink-0 text-fg-3" aria-hidden />
          )}
          <span className="min-w-0 flex-1" id={hint}>
            {file ? (
              <>
                <span className="block truncate font-medium">{file.name}</span>
                <span className="text-[13px] text-fg-3">
                  Drop another here, or click to change it.
                </span>
              </>
            ) : (
              <>
                <span className="font-medium">Drop {what} here</span>
                <span className="text-[13px] text-fg-3"> or click to choose one.</span>
              </>
            )}
          </span>
          <input
            type="file"
            accept={accept}
            aria-label={label}
            aria-describedby={hint}
            aria-invalid={problem ? true : undefined}
            disabled={disabled}
            className="sr-only"
            onChange={(e) => {
              take(e.target.files)
              e.target.value = ''
            }}
          />
        </label>
      </div>
      {problem && (
        <p role="alert" className="text-xs text-danger-text">
          {problem}
        </p>
      )}
    </div>
  )
}
