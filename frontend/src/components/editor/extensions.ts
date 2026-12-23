import OfficePaste from '@intevation/tiptap-extension-office-paste'
import { Extension } from '@tiptap/core'
import Image from '@tiptap/extension-image'
import { TableKit } from '@tiptap/extension-table'
import TextAlign from '@tiptap/extension-text-align'
import { Placeholder } from '@tiptap/extensions'
import { Plugin } from '@tiptap/pm/state'
import StarterKit from '@tiptap/starter-kit'

/**
 * What the editor keeps. The server's cleaner (internal/richtext) allows
 * exactly this, so nothing typed here disappears on saving.
 *
 * Fonts, sizes and colours from Word are dropped on purpose, so pages look
 * like the rest of the site.
 */
export const extensions = (onPicturesDropped: () => void) => [
  StarterKit.configure({
    heading: { levels: [2, 3, 4] },
    code: false,
    codeBlock: false,
    link: { openOnClick: false, autolink: true, HTMLAttributes: { rel: 'noopener noreferrer' } },
  }),
  TextAlign.configure({
    types: ['heading', 'paragraph'],
    alignments: ['left', 'center', 'right', 'justify'],
  }),
  TableKit.configure({ table: { resizable: false } }),
  Image.configure({ inline: false }),
  Placeholder.configure({ placeholder: 'Type, or paste from Word' }),
  // Word's lists arrive as paragraphs; this turns them back into lists.
  OfficePaste,
  FromWord.configure({ onPicturesDropped }),
]

/**
 * Tidies what is pasted. Word's Heading 1 becomes the editor's first level of
 * heading, as the page's title is the only level 1. Pictures inside text
 * pasted from Word point at files on the person's own computer, which no one
 * else can see: they are left out, and the person told.
 */
export const FromWord = Extension.create<{ onPicturesDropped: () => void }>({
  name: 'fromWord',
  addOptions: () => ({ onPicturesDropped: () => undefined }),
  addProseMirrorPlugins() {
    const { onPicturesDropped } = this.options
    return [
      new Plugin({
        props: {
          transformPastedHTML: (html) => {
            const out = stripLocalPictures(html)
            if (out !== html) onPicturesDropped()
            return lowerHeadings(out)
          },
        },
      }),
    ]
  },
})

/** h1 becomes h2, h2 h3, and anything deeper h4. */
export function lowerHeadings(html: string): string {
  if (!/<h[1-6]\b/i.test(html)) return html
  const doc = new DOMParser().parseFromString(html, 'text/html')
  doc.querySelectorAll('h1, h2, h3, h4, h5, h6').forEach((h) => {
    const level = Math.min(Number(h.tagName[1]) + 1, 4)
    const to = doc.createElement(`h${String(level)}`)
    to.append(...h.childNodes)
    for (const { name, value } of h.attributes) to.setAttribute(name, value)
    h.replaceWith(to)
  })
  return doc.body.innerHTML
}

/** Takes out pictures that are not on the web: file:, cid: and blob: addresses. */
export function stripLocalPictures(html: string): string {
  if (!/<(img|v:imagedata)\b/i.test(html)) return html
  const doc = new DOMParser().parseFromString(html, 'text/html')
  const local = [...doc.querySelectorAll('img, v\\:imagedata')].filter(
    (el) => !/^(https?:|\/)/i.test(el.getAttribute('src') ?? ''),
  )
  local.forEach((el) => {
    el.remove()
  })
  return local.length > 0 ? doc.body.innerHTML : html
}
