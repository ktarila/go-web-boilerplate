import { render, screen } from '@testing-library/react'
import type { Editor } from '@tiptap/core'
import { describe, expect, it, vi } from 'vitest'
import RichText from './RichText'
import { lowerHeadings, stripLocalPictures } from './extensions'

// What Word puts on the clipboard, cut down: lists are paragraphs marked
// mso-list, with the number or bullet as text Word asks to be ignored.
const WORD = `<html xmlns:o="urn:schemas-microsoft-com:office:office" xmlns:w="urn:schemas-microsoft-com:office:word">
<body lang=EN-GB style='tab-interval:36.0pt'>
<!--StartFragment-->
<h1 style='margin-top:12.0pt'><span style='font-family:"Calibri Light"'>Scope of work<o:p></o:p></span></h1>
<p class=MsoNormal>We need <b>two new servers</b>.<o:p></o:p></p>
<p class=MsoListParagraphCxSpFirst style='text-indent:-18.0pt;mso-list:l0 level1 lfo1'><![if !supportLists]><span style='mso-list:Ignore'>1.<span style='font:7.0pt "Times New Roman"'>&nbsp;&nbsp;&nbsp;&nbsp; </span></span><![endif]>Deliver the servers<o:p></o:p></p>
<p class=MsoListParagraphCxSpMiddle style='text-indent:-18.0pt;mso-list:l0 level1 lfo1'><![if !supportLists]><span style='mso-list:Ignore'>2.<span style='font:7.0pt "Times New Roman"'>&nbsp;&nbsp;&nbsp;&nbsp; </span></span><![endif]>Install them<o:p></o:p></p>
<p class=MsoListParagraphCxSpLast style='text-indent:-18.0pt;mso-list:l0 level1 lfo1'><![if !supportLists]><span style='mso-list:Ignore'>3.<span style='font:7.0pt "Times New Roman"'>&nbsp;&nbsp;&nbsp;&nbsp; </span></span><![endif]>Train the staff<o:p></o:p></p>
<p class=MsoListParagraphCxSpFirst style='text-indent:-18.0pt;mso-list:l1 level1 lfo2'><![if !supportLists]><span style='font-family:Symbol;mso-list:Ignore'>·<span style='font:7.0pt "Times New Roman"'>&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp; </span></span><![endif]>Racks<o:p></o:p></p>
<p class=MsoListParagraphCxSpLast style='text-indent:-18.0pt;mso-list:l1 level1 lfo2'><![if !supportLists]><span style='font-family:Symbol;mso-list:Ignore'>·<span style='font:7.0pt "Times New Roman"'>&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp; </span></span><![endif]>Cables<o:p></o:p></p>
<table class=MsoTableGrid border=1 cellspacing=0 cellpadding=0>
 <tr><td colspan=2 style='border:solid windowtext 1.0pt'><p class=MsoNormal><b>Lot 1<o:p></o:p></b></p></td></tr>
 <tr><td><p class=MsoNormal>Servers<o:p></o:p></p></td><td><p class=MsoNormal>4<o:p></o:p></p></td></tr>
</table>
<p class=MsoNormal><img width=200 height=100 src="file:///C:/Users/aisha/AppData/Local/Temp/msohtmlclip1/01/clip_image001.png"><o:p></o:p></p>
<!--EndFragment-->
</body></html>`

const editorOf = (): Editor => {
  const dom = document.querySelector<HTMLElement & { editor: Editor }>('.ProseMirror')
  if (!dom) throw new Error('no editor on the page')
  return dom.editor
}

describe('the editor', () => {
  it('keeps what matters from Word, and turns its lists back into lists', async () => {
    const changed = vi.fn()
    render(<RichText label="Scope of work" value="" onChange={changed} />)
    // jsdom has no ClipboardEvent; any event will do.
    editorOf().view.pasteHTML(WORD, new Event('paste') as ClipboardEvent)
    const html = changed.mock.lastCall?.[0] as string
    expect(html).toMatch(/^<h2>Scope of work<\/h2>/)
    expect(html).toMatch(/<strong>two new servers<\/strong>/)
    expect(html).toMatch(
      /<ol[^>]*>\s*<li><p>Deliver the servers<\/p><\/li>\s*<li><p>Install them<\/p><\/li>\s*<li><p>Train the staff<\/p><\/li>\s*<\/ol>/,
    )
    expect(html).toMatch(/<ul>\s*<li><p>Racks<\/p><\/li>\s*<li><p>Cables<\/p><\/li>\s*<\/ul>/)
    expect(html).toMatch(/<td colspan="2"[^>]*><p><strong>Lot 1<\/strong><\/p><\/td>/)
    expect(html).not.toMatch(/mso-|<o:p|file:|Calibri|1\.\s|·/)
    expect(await screen.findByRole('status')).toHaveTextContent(
      'Pictures in text pasted from Word are left out',
    )
  })

  it('names its buttons, and its box after its label', () => {
    render(<RichText label="Advert" value="<p>Hello</p>" onChange={() => undefined} />)
    expect(screen.getByRole('textbox', { name: 'Advert' })).toHaveTextContent('Hello')
    expect(screen.getByRole('button', { name: 'Numbered list' })).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Insert a picture' })).toBeNull()
  })
})

describe('pictures in pasted text', () => {
  it('are kept only if they are on the web', () => {
    const out = stripLocalPictures(
      '<p><img src="file:///C:/x.png"><img src="cid:image001"><img src="https://example.com/a.png"></p>',
    )
    expect(out).toBe('<p><img src="https://example.com/a.png"></p>')
    expect(stripLocalPictures('<p>No pictures</p>')).toBe('<p>No pictures</p>')
  })
})

describe('headings in pasted text', () => {
  it('move down a level, as the page title is the only first level', () => {
    expect(lowerHeadings('<h1 style="x">A</h1><h2>B</h2><h3>C</h3><h6>D</h6>')).toBe(
      '<h2 style="x">A</h2><h3>B</h3><h4>C</h4><h4>D</h4>',
    )
  })
})
