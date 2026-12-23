import { useState } from 'react'
import { Eye, Send } from 'lucide-react'
import { LazyRichText } from '@/components/editor/LazyRichText'
import { Alert } from '@/components/ui/Alert'
import { Button } from '@/components/ui/Button'
import { Card } from '@/components/ui/Card'
import { EmptyState } from '@/components/ui/EmptyState'
import { SelectField, SwitchField, TextField } from '@/components/ui/Field'
import { PageHeader } from '@/components/ui/PageHeader'
import { StatusPill } from '@/components/ui/StatusPill'

const COLOURS = [
  ['Page', 'bg-page'],
  ['Surface', 'bg-surface'],
  ['Raised', 'bg-raised'],
  ['Sunken', 'bg-sunken'],
  ['Line', 'bg-line'],
  ['Text', 'bg-fg'],
  ['Accent', 'bg-accent'],
  ['Panel', 'bg-panel'],
  ['Marigold', 'bg-marigold'],
  ['Coral', 'bg-coral'],
  ['Mint', 'bg-mint'],
  ['Sky', 'bg-sky'],
] as const

/** Every basic component in one place, at /app/design, to check a change of theme. */
export function DesignPage() {
  const [size, setSize] = useState('m')
  const [text, setText] = useState(
    '<h2>A heading</h2><p>Some <strong>bold</strong> text.</p><ol><li><p>One</p></li><li><p>Two</p></li></ol>',
  )
  return (
    <div className="flex flex-col gap-4">
      <PageHeader
        title="Design"
        description="The colours and components the app is built from. Switch theme to check both."
      />
      <div className="grid gap-4 lg:grid-cols-2">
        <Card title="Colours" description="All set in src/styles/theme.css">
          <ul className="grid grid-cols-3 gap-3 sm:grid-cols-4">
            {COLOURS.map(([name, className]) => (
              <li key={name} className="text-xs font-medium">
                <span
                  className={`mb-1.5 block h-12 rounded-field border border-line ${className}`}
                />
                {name}
              </li>
            ))}
          </ul>
        </Card>
        <Card title="Buttons and status">
          <div className="flex flex-wrap gap-2">
            <Button>
              <Send className="size-4" aria-hidden />
              Primary
            </Button>
            <Button variant="secondary">Secondary</Button>
            <Button variant="outline">Outline</Button>
            <Button variant="ghost">
              <Eye className="size-4" aria-hidden />
              Ghost
            </Button>
            <Button variant="danger">Danger</Button>
            <Button variant="dangerOutline">Danger, outline</Button>
            <Button disabled>Not available</Button>
          </div>
          <div className="mt-5 flex flex-wrap gap-2">
            <StatusPill tone="done">Done</StatusPill>
            <StatusPill tone="waiting">Waiting</StatusPill>
            <StatusPill tone="problem">Problem</StatusPill>
            <StatusPill tone="info">Information</StatusPill>
            <StatusPill tone="neutral">Draft</StatusPill>
          </div>
        </Card>
        <Card title="Forms">
          <div className="grid gap-4 sm:grid-cols-2">
            <TextField label="Name" placeholder="Ada Obi" />
            <SelectField
              label="Size"
              value={size}
              onChange={setSize}
              options={[
                { value: 's', label: 'Small' },
                { value: 'm', label: 'Medium' },
                { value: 'l', label: 'Large' },
              ]}
            />
            <TextField label="How many" type="number" defaultValue={1} hint="At most 10" />
            <TextField label="Email" defaultValue="someone@" error="Enter a full email address." />
            <div className="sm:col-span-2">
              <SwitchField label="Email me" hint="As well as telling me here" defaultChecked />
            </div>
          </div>
        </Card>
        <Card title="Messages">
          <div className="flex flex-col gap-2">
            <Alert tone="success">Saved.</Alert>
            <Alert tone="notice">Your session is about to end.</Alert>
            <Alert tone="error">That did not work.</Alert>
          </div>
          <EmptyState title="Nothing here yet" description="What a list says when it is empty." />
        </Card>
        <Card
          title="Text editor"
          description="Paste from Word to see what is kept: headings, bold, lists, tables and alignment"
          className="lg:col-span-2"
        >
          <div className="grid gap-5 xl:grid-cols-2">
            <LazyRichText label="Text" value={text} onChange={setText} />
            <pre className="max-h-96 min-h-60 overflow-auto rounded-field bg-raised p-4 font-mono text-xs whitespace-pre-wrap text-fg-2">
              {text}
            </pre>
          </div>
        </Card>
      </div>
    </div>
  )
}
