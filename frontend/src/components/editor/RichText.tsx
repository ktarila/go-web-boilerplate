import { useEffect, useId, useRef, useState, type ChangeEvent } from 'react'
import { EditorContent, useEditor, useEditorState, type Editor } from '@tiptap/react'
import {
  AlignCenter,
  AlignJustify,
  AlignLeft,
  AlignRight,
  Bold,
  Columns3,
  Heading2,
  Heading3,
  ImagePlus,
  Italic,
  Link as LinkIcon,
  List,
  ListOrdered,
  Quote,
  Redo2,
  Rows3,
  Sheet,
  Trash2,
  Underline,
  Undo2,
  type LucideIcon,
} from 'lucide-react'
import { cn } from '@/lib/cn'
import { extensions } from './extensions'

export interface RichTextProps {
  label: string
  /** HTML, as the server cleaned it. */
  value: string
  onChange: (html: string) => void
  hint?: string | undefined
  error?: string | undefined
  /** Uploads a picture and gives its address. Without it, pictures cannot be added. */
  onPicture?: ((file: File) => Promise<string>) | undefined
}

/**
 * The one editor for adverts, scopes of work, memos, letters and the website.
 * Text pasted from Word keeps its headings, bold, lists and tables. Load it
 * through LazyRichText, so that pages without it stay light.
 */
export default function RichText({
  label,
  value,
  onChange,
  hint,
  error,
  onPicture,
}: RichTextProps) {
  const id = useId()
  const [dropped, setDropped] = useState(false)
  // Made once: new ones on every render would rebuild the editor.
  const [kit] = useState(() =>
    extensions(() => {
      setDropped(true)
    }),
  )
  const editor = useEditor({
    extensions: kit,
    content: value,
    onUpdate: ({ editor: e }) => {
      onChange(e.isEmpty ? '' : e.getHTML())
    },
    editorProps: {
      attributes: {
        id,
        role: 'textbox',
        'aria-multiline': 'true',
        'aria-labelledby': `${id}-label`,
        ...(hint || error ? { 'aria-describedby': `${id}-note` } : {}),
        ...(error ? { 'aria-invalid': 'true' } : {}),
        class: 'rich min-h-48 px-4 py-3 focus:outline-none',
      },
    },
  })
  // A value changed from outside, such as a reset, replaces the text.
  useEffect(() => {
    if (editor.isDestroyed || !editor.isInitialized) return
    if (editor.getHTML() !== value && !(editor.isEmpty && value === '')) {
      editor.commands.setContent(value, { emitUpdate: false })
    }
  }, [editor, value])

  const note = error ?? hint
  return (
    <div className="flex min-w-0 flex-col gap-1.5">
      <span id={`${id}-label`} className="text-[13px] font-semibold text-fg-2">
        {label}
      </span>
      <div
        className={cn(
          'min-w-0 overflow-hidden rounded-card border border-line-strong bg-surface transition-colors focus-within:border-accent focus-within:ring-3 focus-within:ring-accent/20',
          error && 'border-danger',
        )}
      >
        <Toolbar editor={editor} onPicture={onPicture} />
        <EditorContent editor={editor} />
      </div>
      {dropped && (
        <p role="status" className="text-[13px] text-warn-text">
          Pictures in text pasted from Word are left out. Add each one with the picture button.
        </p>
      )}
      {note && (
        <p
          id={`${id}-note`}
          className={cn('text-[13px]', error ? 'text-danger-text' : 'text-fg-3')}
        >
          {note}
        </p>
      )}
    </div>
  )
}

function Toolbar({ editor, onPicture }: { editor: Editor; onPicture: RichTextProps['onPicture'] }) {
  const on = useEditorState({
    editor,
    selector: ({ editor: e }) => ({
      bold: e.isActive('bold'),
      italic: e.isActive('italic'),
      underline: e.isActive('underline'),
      h2: e.isActive('heading', { level: 2 }),
      h3: e.isActive('heading', { level: 3 }),
      bullets: e.isActive('bulletList'),
      numbers: e.isActive('orderedList'),
      quote: e.isActive('blockquote'),
      link: e.isActive('link'),
      table: e.isActive('table'),
      align:
        (['center', 'right', 'justify'] as const).find((a) => e.isActive({ textAlign: a })) ??
        'left',
      undo: e.can().undo(),
      redo: e.can().redo(),
    }),
  })
  const file = useRef<HTMLInputElement>(null)
  const [uploading, setUploading] = useState(false)
  const run = () => editor.chain().focus()

  const setLink = () => {
    const before = editor.getAttributes('link').href as string | undefined
    // A one-off question for a toolbar button.
    const url = window.prompt('Link address (leave empty to remove the link)', before ?? 'https://')
    if (url === null) return
    if (url.trim() === '') run().extendMarkRange('link').unsetLink().run()
    else run().extendMarkRange('link').setLink({ href: url.trim() }).run()
  }
  const picked = (e: ChangeEvent<HTMLInputElement>) => {
    const chosen = e.target.files?.[0]
    e.target.value = ''
    if (!chosen || !onPicture) return
    setUploading(true)
    onPicture(chosen)
      .then((src) => run().setImage({ src, alt: '' }).run())
      .catch(() => undefined) // the uploader says what went wrong
      .finally(() => {
        setUploading(false)
      })
  }

  return (
    <div
      role="toolbar"
      aria-label="Formatting"
      className="flex flex-wrap items-center gap-0.5 border-b border-line bg-raised p-1.5"
    >
      <Tool label="Undo" icon={Undo2} disabled={!on.undo} onClick={() => run().undo().run()} />
      <Tool label="Redo" icon={Redo2} disabled={!on.redo} onClick={() => run().redo().run()} />
      <Gap />
      <Tool
        label="Heading"
        icon={Heading2}
        on={on.h2}
        onClick={() => run().toggleHeading({ level: 2 }).run()}
      />
      <Tool
        label="Subheading"
        icon={Heading3}
        on={on.h3}
        onClick={() => run().toggleHeading({ level: 3 }).run()}
      />
      <Tool label="Bold" icon={Bold} on={on.bold} onClick={() => run().toggleBold().run()} />
      <Tool
        label="Italic"
        icon={Italic}
        on={on.italic}
        onClick={() => run().toggleItalic().run()}
      />
      <Tool
        label="Underline"
        icon={Underline}
        on={on.underline}
        onClick={() => run().toggleUnderline().run()}
      />
      <Gap />
      <Tool
        label="Bulleted list"
        icon={List}
        on={on.bullets}
        onClick={() => run().toggleBulletList().run()}
      />
      <Tool
        label="Numbered list"
        icon={ListOrdered}
        on={on.numbers}
        onClick={() => run().toggleOrderedList().run()}
      />
      <Tool
        label="Quote"
        icon={Quote}
        on={on.quote}
        onClick={() => run().toggleBlockquote().run()}
      />
      <Gap />
      {(
        [
          ['left', 'Align left', AlignLeft],
          ['center', 'Centre', AlignCenter],
          ['right', 'Align right', AlignRight],
          ['justify', 'Justify', AlignJustify],
        ] as const
      ).map(([align, label, icon]) => (
        <Tool
          key={align}
          label={label}
          icon={icon}
          on={on.align === align}
          onClick={() => run().setTextAlign(align).run()}
        />
      ))}
      <Gap />
      <Tool label="Link" icon={LinkIcon} on={on.link} onClick={setLink} />
      <Tool
        label="Insert a table"
        icon={Sheet}
        onClick={() => run().insertTable({ rows: 3, cols: 3, withHeaderRow: true }).run()}
      />
      {on.table && (
        <>
          <Tool label="Add a row" icon={Rows3} onClick={() => run().addRowAfter().run()} />
          <Tool label="Add a column" icon={Columns3} onClick={() => run().addColumnAfter().run()} />
          <Tool label="Delete the table" icon={Trash2} onClick={() => run().deleteTable().run()} />
        </>
      )}
      {onPicture && (
        <>
          <Tool
            label={uploading ? 'Uploading the picture…' : 'Insert a picture'}
            icon={ImagePlus}
            disabled={uploading}
            onClick={() => file.current?.click()}
          />
          <input
            ref={file}
            type="file"
            tabIndex={-1}
            aria-hidden
            accept="image/png,image/jpeg,image/gif,image/webp"
            className="hidden"
            onChange={picked}
          />
        </>
      )}
    </div>
  )
}

function Tool({
  label,
  icon: Icon,
  on,
  disabled,
  onClick,
}: {
  label: string
  icon: LucideIcon
  on?: boolean
  disabled?: boolean
  onClick: () => void
}) {
  return (
    <button
      type="button"
      title={label}
      aria-label={label}
      aria-pressed={on}
      disabled={disabled}
      // Keeps the selection in the text while the button is pressed.
      onMouseDown={(e) => {
        e.preventDefault()
      }}
      onClick={onClick}
      className={cn(
        'flex size-10 items-center justify-center rounded-field text-fg-2 transition-colors hover:bg-sunken hover:text-fg disabled:opacity-40 sm:size-8',
        on && 'bg-ink text-on-ink hover:bg-ink hover:text-on-ink',
      )}
    >
      <Icon className="size-4" strokeWidth={2} aria-hidden />
    </button>
  )
}

const Gap = () => <span className="mx-1 h-5 w-px bg-line" aria-hidden />
