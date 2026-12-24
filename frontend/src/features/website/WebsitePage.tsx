import { useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { ExternalLink, FilePlus2, Pencil, Plus, Trash2 } from 'lucide-react'
import { useNavigate } from 'react-router'
import { api, body, type Schema } from '@/api/client'
import { MOST } from '@/api/limits'
import { ApiProblem } from '@/api/problem'
import { fieldError, message } from '@/api/query-client'
import { useCan } from '@/auth/can'
import { Action } from '@/components/ui/Action'
import { Alert } from '@/components/ui/Alert'
import { Button } from '@/components/ui/Button'
import { Card, ListCard } from '@/components/ui/Card'
import { CardList, Tag } from '@/components/ui/CardList'
import { Dialog, DialogButtons } from '@/components/ui/Dialog'
import { TextAreaField, TextField } from '@/components/ui/Field'
import { Loaded } from '@/components/ui/Loaded'
import { PageHeader } from '@/components/ui/PageHeader'
import { StatusPill } from '@/components/ui/StatusPill'
import { toast } from '@/components/ui/toast'
import { When } from '@/components/ui/When'
import type { SiteLink } from '@/features/site/Blocks'
import { useSite } from '@/features/site/site'
import { NotAllowed } from '@/routes/ErrorPage'

type Summary = Schema['PageSummary']

/** How a page stands, in words. */
export function StatePill({ state }: { state: Summary['state'] }) {
  switch (state) {
    case 'published':
      return <StatusPill tone="done">Published</StatusPill>
    case 'changed':
      return <StatusPill tone="waiting">Changes not published</StatusPill>
    case 'draft':
      return <StatusPill tone="neutral">Draft</StatusPill>
  }
}

/** The website's pages, and the links every page shares. */
export function WebsitePage() {
  const allowed = useCan('listPages')
  const [adding, setAdding] = useState(false)
  const pages = useQuery({
    queryKey: ['cms_pages'],
    queryFn: () => body(api.GET('/api/v1/cms/pages')),
    enabled: allowed,
  })
  if (!allowed) return <NotAllowed />
  return (
    <div className="flex flex-col gap-5">
      <PageHeader
        title="Website"
        description="The public pages. A change is a draft until it is published, so visitors never see work in progress."
        actions={
          <Button
            onClick={() => {
              setAdding(true)
            }}
          >
            <Plus className="size-4" aria-hidden />
            New page
          </Button>
        }
      />
      <ListCard title="Pages">
        <Loaded query={pages}>
          {(list) => (
            <CardList
              label="Pages"
              rows={list}
              rowKey={(p) => p.id}
              rowTo={(p) => `/app/website/${p.id}`}
              empty="No pages yet"
              card={(p) => ({
                tags: <Tag>{p.slug === '' ? '/ (home)' : `/${p.slug}`}</Tag>,
                status: <StatePill state={p.state} />,
                title: p.title,
                facts: [['Last changed', <When key="w" at={p.updatedAt} />]],
                actions: (
                  <>
                    <Action
                      icon={Pencil}
                      label="Edit"
                      tone="blue"
                      on={p.title}
                      to={`/app/website/${p.id}`}
                    />
                    {p.state !== 'draft' && (
                      <Action
                        icon={ExternalLink}
                        label="View on the website"
                        tone="green"
                        on={p.title}
                        to={`/${p.slug}`}
                      />
                    )}
                  </>
                ),
              })}
            />
          )}
        </Loaded>
      </ListCard>
      <SiteCard />
      {adding && (
        <NewPage
          onClose={() => {
            setAdding(false)
          }}
        />
      )}
    </div>
  )
}

/** An address from a title: "Opening hours" is opening-hours. */
const addressOf = (title: string): string =>
  title
    .toLowerCase()
    .normalize('NFKD')
    .replace(/[^a-z0-9]+/g, '-')
    .replace(/^-|-$/g, '')
    .slice(0, 60)

function NewPage({ onClose }: { onClose: () => void }) {
  const navigate = useNavigate()
  const [title, setTitle] = useState('')
  const [slug, setSlug] = useState<string | null>(null)
  const create = useMutation({
    mutationFn: () =>
      body(api.POST('/api/v1/cms/pages', { body: { title, slug: slug ?? addressOf(title) } })),
    onSuccess: (p) => {
      void navigate(`/app/website/${p.id}`)
    },
  })
  return (
    <Dialog title="New page" icon={FilePlus2} onClose={onClose}>
      <form
        noValidate
        className="flex flex-col gap-4"
        onSubmit={(e) => {
          e.preventDefault()
          create.mutate()
        }}
      >
        <TextField
          label="Title"
          placeholder="Opening hours"
          value={title}
          onChange={(e) => {
            setTitle(e.target.value)
          }}
          error={fieldError(create.error, 'title')}
        />
        <TextField
          label="Address"
          hint="After the site's name: small letters, numbers and dashes"
          value={slug ?? addressOf(title)}
          onChange={(e) => {
            setSlug(e.target.value)
          }}
          error={fieldError(create.error, 'slug')}
        />
        <p className="text-[13px] text-fg-3">
          It starts as a draft. Nobody else sees it until you publish it.
        </p>
        <DialogButtons>
          <Button variant="secondary" onClick={onClose}>
            Cancel
          </Button>
          <Button type="submit" disabled={create.isPending}>
            Create the page
          </Button>
        </DialogButtons>
      </form>
    </Dialog>
  )
}

/** The links in the header and footer of every page, and the footer's line. */
function SiteCard() {
  const site = useSite()
  return (
    <Card
      title="Header and footer"
      description="On every page of the website. A change here is live as soon as it is saved."
    >
      <Loaded query={site}>{(s) => <SiteForm site={s} />}</Loaded>
    </Card>
  )
}

function SiteForm({ site }: { site: Schema['Site'] }) {
  const queryClient = useQueryClient()
  // What the form started from, to tell its changes from someone else's.
  const [start, setStart] = useState(site)
  const [edit, setEdit] = useState(site)
  const dirty = JSON.stringify(edit) !== JSON.stringify(start)
  const overtaken = JSON.stringify(site) !== JSON.stringify(start)
  // Someone else's save shows at once, but never replaces what is being typed.
  if (overtaken && !dirty) {
    setStart(site)
    setEdit(site)
  }
  const save = useMutation({
    mutationFn: () => body(api.PUT('/api/v1/cms/site', { body: edit })),
    onSuccess: (saved) => {
      queryClient.setQueryData(['cms_site'], saved)
      setStart(saved)
      setEdit(saved)
      toast('Saved. Every page shows it now.')
    },
  })
  const error = (field: string) => fieldError(save.error, field)
  return (
    <form
      noValidate
      className="flex flex-col gap-5"
      onSubmit={(e) => {
        e.preventDefault()
        save.mutate()
      }}
    >
      {save.error &&
        !(save.error instanceof ApiProblem && Object.keys(save.error.fields).length) && (
          <Alert tone="error">{message(save.error)}</Alert>
        )}
      {overtaken && dirty && (
        <Alert tone="notice">
          Someone else has changed the header or footer since you started. Saving replaces their
          changes with yours.
        </Alert>
      )}
      <div className="grid gap-5 lg:grid-cols-2">
        <Links
          name="Header links"
          hint={`Beside the name. At most ${String(MOST.Site.header)}.`}
          where="header"
          links={edit.header}
          most={MOST.Site.header}
          error={error}
          onChange={(header) => {
            setEdit({ ...edit, header })
          }}
        />
        <Links
          name="Footer links"
          hint={`At the foot of every page. At most ${String(MOST.Site.footer)}.`}
          where="footer"
          links={edit.footer}
          most={MOST.Site.footer}
          error={error}
          onChange={(footer) => {
            setEdit({ ...edit, footer })
          }}
        />
      </div>
      <TextAreaField
        label="Footer line"
        hint="Under the name, at the foot of every page"
        rows={2}
        value={edit.note}
        onChange={(e) => {
          setEdit({ ...edit, note: e.target.value })
        }}
        error={error('note')}
      />
      <div>
        <Button type="submit" disabled={!dirty || save.isPending}>
          Save header and footer
        </Button>
      </div>
    </form>
  )
}

function Links({
  name,
  hint,
  where,
  links,
  most,
  error,
  onChange,
}: {
  name: string
  hint: string
  where: 'header' | 'footer'
  links: SiteLink[]
  most: number
  error: (field: string) => string | undefined
  onChange: (links: SiteLink[]) => void
}) {
  const set = (i: number, to: Partial<SiteLink>) => {
    onChange(links.map((l, j) => (j === i ? { ...l, ...to } : l)))
  }
  return (
    <fieldset className="flex min-w-0 flex-col gap-3">
      <legend className="mb-1 font-semibold">{name}</legend>
      <p className="-mt-2 text-[13px] text-fg-3">{hint}</p>
      {links.map((l, i) => (
        // Links have no ids; the position is what they are.
        <div
          key={i}
          className="relative grid gap-3 rounded-card bg-raised p-4 pr-14 sm:grid-cols-2"
        >
          <TextField
            label="Words"
            value={l.label}
            onChange={(e) => {
              set(i, { label: e.target.value })
            }}
            error={error(`${where}.${String(i)}.label`)}
          />
          <TextField
            label="Goes to"
            placeholder="/opening-hours"
            value={l.href}
            onChange={(e) => {
              set(i, { href: e.target.value })
            }}
            error={error(`${where}.${String(i)}.href`)}
          />
          <button
            type="button"
            aria-label={`Remove ${name.toLowerCase().replace(' links', ' link')} ${String(i + 1)}`}
            onClick={() => {
              onChange(links.filter((_, j) => j !== i))
            }}
            className="absolute top-3 right-3 flex size-9 items-center justify-center rounded-field text-fg-3 hover:bg-danger-soft hover:text-danger-text"
          >
            <Trash2 className="size-4" aria-hidden />
          </button>
        </div>
      ))}
      {links.length < most && (
        <Button
          variant="secondary"
          className="self-start"
          onClick={() => {
            onChange([...links, { label: '', href: '' }])
          }}
        >
          <Plus className="size-4" aria-hidden />
          Add a link
        </Button>
      )}
    </fieldset>
  )
}
