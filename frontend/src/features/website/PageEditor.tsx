import { useRef, useState } from 'react'
import { useQuery } from '@tanstack/react-query'
import { ArrowDown, ArrowUp, Eye, Globe, Save, Trash2, Undo2, type LucideIcon } from 'lucide-react'
import { useBlocker, useNavigate, useParams } from 'react-router'
import { api, body, type Schema } from '@/api/client'
import { ApiProblem } from '@/api/problem'
import { fieldError, message } from '@/api/query-client'
import { Alert } from '@/components/ui/Alert'
import { Button } from '@/components/ui/Button'
import { Card } from '@/components/ui/Card'
import { Dialog, DialogButtons } from '@/components/ui/Dialog'
import { TextAreaField, TextField } from '@/components/ui/Field'
import { Loaded } from '@/components/ui/Loaded'
import { PageHeader } from '@/components/ui/PageHeader'
import { toast } from '@/components/ui/toast'
import { useCan } from '@/auth/can'
import { NotAllowed } from '@/routes/ErrorPage'
import { BlockForm } from './BlockForm'
import { usePageActions } from './pageActions'
import { blank, kindOf, KINDS, OFFERED } from './kinds'
import { StatePill } from './WebsitePage'

type Page = Schema['Page']

export function PageEditor() {
  const { id = '' } = useParams()
  const allowed = useCan('listPages')
  const page = useQuery({
    queryKey: ['cms_pages', id],
    queryFn: () => body(api.GET('/api/v1/cms/pages/{id}', { params: { path: { id } } })),
    enabled: allowed,
    // Someone else's save must not replace what is being typed.
    refetchOnWindowFocus: false,
  })
  if (!allowed) return <NotAllowed />
  return <Loaded query={page}>{(p) => <Editor key={p.id} page={p} />}</Loaded>
}

const snapshot = (slug: string, draft: Page['draft']): string => JSON.stringify({ slug, draft })

function Editor({ page: start }: { page: Page }) {
  const navigate = useNavigate()
  const [page, setPage] = useState(start)
  const [slug, setSlug] = useState(start.slug)
  const [draft, setDraft] = useState(start.draft)
  const [confirm, setConfirm] = useState<'delete' | 'unpublish' | 'discard' | null>(null)
  const saved = snapshot(page.slug, page.draft)
  const dirty = snapshot(slug, draft) !== saved
  const home = page.slug === ''

  // Set when the page itself moves on, having saved: to its preview, or away once deleted.
  const leaving = useRef(false)
  const { save, publish, unpublish, discard, remove } = usePageActions(page.id, {
    loaded: (p) => {
      setPage(p)
      setSlug(p.slug)
      setDraft(p.draft)
      setConfirm(null)
    },
    deleted: () => {
      leaving.current = true
      void navigate('/app/website', { replace: true })
    },
  })

  const blocker = useBlocker(
    ({ currentLocation, nextLocation }) =>
      dirty && !leaving.current && currentLocation.pathname !== nextLocation.pathname,
  )

  const busy = save.isPending || publish.isPending
  const failed = save.error ?? publish.error ?? unpublish.error ?? discard.error ?? remove.error
  const error = (field: string) => fieldError(save.error ?? publish.error, field)
  const setBlocks = (blocks: Page['draft']['blocks']) => {
    setDraft({ ...draft, blocks })
  }
  const move = (i: number, by: number) => {
    const blocks = [...draft.blocks]
    const [b] = blocks.splice(i, 1)
    if (b) blocks.splice(i + by, 0, b)
    setBlocks(blocks)
  }

  const saveThen = async (then?: () => Promise<unknown>) => {
    if (dirty) await save.mutateAsync({ slug, draft })
    await then?.()
  }

  return (
    <div className="flex flex-col gap-5">
      <PageHeader
        under={{ to: '/app/website', label: 'Website' }}
        title={draft.title || 'Untitled page'}
        description={home ? 'The home page, at /' : `At /${page.slug}`}
        actions={
          <>
            <Button
              variant="outline"
              disabled={busy}
              onClick={() => {
                void saveThen(async () => {
                  leaving.current = true
                  await navigate(`/preview/${page.id}`)
                }).catch(() => undefined)
              }}
            >
              <Eye className="size-4" aria-hidden />
              Preview
            </Button>
            <Button
              variant="secondary"
              disabled={busy || !dirty}
              onClick={() => {
                save.mutate(
                  { slug, draft },
                  {
                    onSuccess: () => {
                      toast('Draft saved. The website is unchanged until you publish.')
                    },
                  },
                )
              }}
            >
              <Save className="size-4" aria-hidden />
              Save draft
            </Button>
            <Button
              disabled={busy || (!dirty && page.state === 'published')}
              onClick={() => {
                void saveThen(() => publish.mutateAsync()).catch(() => undefined)
              }}
            >
              <Globe className="size-4" aria-hidden />
              Publish
            </Button>
          </>
        }
      />
      <div className="flex flex-wrap items-center gap-3 text-[14px] text-fg-2">
        <StatePill state={page.state} />
        {dirty && <span className="font-semibold text-warn-text">Changes not saved</span>}
      </div>
      {failed && (
        <Alert tone="error">
          {failed instanceof ApiProblem && Object.keys(failed.fields).length > 0
            ? 'Some of the page needs changing. It is marked below.'
            : message(failed)}
        </Alert>
      )}

      <Card title="Page">
        <div className="grid gap-4 sm:grid-cols-2">
          <TextField
            label="Title"
            hint="In the browser's tab, and the heading when the page has no hero"
            value={draft.title}
            onChange={(e) => {
              setDraft({ ...draft, title: e.target.value })
            }}
            error={error('title')}
          />
          <TextField
            label="Address"
            hint={home ? 'The home page is always at /' : 'Small letters, numbers and dashes'}
            disabled={home}
            value={home ? '/' : slug}
            onChange={(e) => {
              setSlug(e.target.value)
            }}
            error={error('slug')}
          />
          <div className="sm:col-span-2">
            <TextAreaField
              label="Summary"
              hint="Shown by search engines and when the page is shared. One or two sentences."
              rows={2}
              value={draft.description}
              onChange={(e) => {
                setDraft({ ...draft, description: e.target.value })
              }}
              error={error('description')}
            />
          </div>
        </div>
      </Card>

      {draft.blocks.map((b, i) => {
        const kind = kindOf(b.type)
        const n = String(i + 1)
        return (
          <Card
            key={b.id}
            icon={kind.icon}
            title={`${n}. ${kind.label}`}
            description={kind.about}
            actions={
              <div className="flex gap-1">
                <Round
                  icon={ArrowUp}
                  label={`Move block ${n} up`}
                  disabled={i === 0}
                  onClick={() => {
                    move(i, -1)
                  }}
                />
                <Round
                  icon={ArrowDown}
                  label={`Move block ${n} down`}
                  disabled={i === draft.blocks.length - 1}
                  onClick={() => {
                    move(i, 1)
                  }}
                />
                <Round
                  icon={Trash2}
                  label={`Remove block ${n}`}
                  danger
                  onClick={() => {
                    setBlocks(draft.blocks.filter((_, j) => j !== i))
                  }}
                />
              </div>
            }
          >
            {error(`blocks.${String(i)}.type`) && (
              <p className="mb-3 text-[13px] text-danger-text">
                {error(`blocks.${String(i)}.type`)}
              </p>
            )}
            <BlockForm
              block={b}
              onChange={(next) => {
                setBlocks(draft.blocks.map((x, j) => (j === i ? next : x)))
              }}
              error={(field) => error(`blocks.${String(i)}.${field}`)}
            />
          </Card>
        )
      })}

      <Card
        title="Add a block"
        description={error('blocks') ?? 'It goes at the end; move it from there.'}
      >
        <div className="grid gap-2 sm:grid-cols-2 xl:grid-cols-4">
          {OFFERED.map((kind) => {
            const { label, about, icon: Icon } = KINDS[kind]
            return (
              <button
                key={kind}
                type="button"
                onClick={() => {
                  setBlocks([...draft.blocks, blank(kind)])
                }}
                className="flex items-center gap-3 rounded-card bg-raised p-3 text-left transition-colors hover:bg-sunken"
              >
                <span className="flex size-10 shrink-0 items-center justify-center rounded-field bg-surface ">
                  <Icon className="size-4.5" aria-hidden />
                </span>
                <span className="min-w-0">
                  <span className="block font-semibold">{label}</span>
                  <span className="block text-[13px] text-fg-3">{about}</span>
                </span>
              </button>
            )
          })}
        </div>
      </Card>

      {(page.state === 'changed' || page.can.unpublish || page.can.delete) && (
        <Card title="More">
          <div className="flex flex-wrap gap-2">
            {page.state === 'changed' && (
              <Button
                variant="outline"
                onClick={() => {
                  setConfirm('discard')
                }}
              >
                <Undo2 className="size-4" aria-hidden />
                Throw away changes
              </Button>
            )}
            {page.can.unpublish && (
              <Button
                variant="outline"
                onClick={() => {
                  setConfirm('unpublish')
                }}
              >
                Take off the website
              </Button>
            )}
            {page.can.delete && (
              <Button
                variant="danger"
                onClick={() => {
                  setConfirm('delete')
                }}
              >
                <Trash2 className="size-4" aria-hidden />
                Delete the page
              </Button>
            )}
          </div>
        </Card>
      )}

      {confirm && (
        <Confirm
          what={confirm}
          busy={discard.isPending || unpublish.isPending || remove.isPending}
          onClose={() => {
            setConfirm(null)
          }}
          onYes={() => {
            if (confirm === 'delete') remove.mutate()
            else if (confirm === 'unpublish') unpublish.mutate()
            else discard.mutate()
          }}
        />
      )}
      {blocker.state === 'blocked' && (
        <Dialog
          title="Leave without saving?"
          icon={Save}
          onClose={() => {
            blocker.reset()
          }}
        >
          <p>Your changes to this page have not been saved, and will be lost.</p>
          <DialogButtons>
            <Button
              variant="secondary"
              onClick={() => {
                blocker.reset()
              }}
            >
              Stay
            </Button>
            <Button
              variant="danger"
              onClick={() => {
                blocker.proceed()
              }}
            >
              Leave
            </Button>
          </DialogButtons>
        </Dialog>
      )}
    </div>
  )
}

const QUESTIONS = {
  delete: ['Delete this page?', 'It goes from the website, and cannot be brought back.', 'Delete'],
  unpublish: [
    'Take this page off the website?',
    'Visitors will no longer find it. Its draft stays, to publish again.',
    'Take it off',
  ],
  discard: [
    'Throw away the changes?',
    'The draft goes back to what is on the website now.',
    'Throw them away',
  ],
} as const

function Confirm({
  what,
  busy,
  onClose,
  onYes,
}: {
  what: keyof typeof QUESTIONS
  busy: boolean
  onClose: () => void
  onYes: () => void
}) {
  const [title, detail, yes] = QUESTIONS[what]
  return (
    <Dialog title={title} icon={what === 'delete' ? Trash2 : Undo2} tone="red" onClose={onClose}>
      <p>{detail}</p>
      <DialogButtons>
        <Button variant="secondary" onClick={onClose}>
          Cancel
        </Button>
        <Button variant="danger" disabled={busy} onClick={onYes}>
          {yes}
        </Button>
      </DialogButtons>
    </Dialog>
  )
}

function Round({
  icon: Icon,
  label,
  danger,
  disabled,
  onClick,
}: {
  icon: LucideIcon
  label: string
  danger?: boolean
  disabled?: boolean
  onClick: () => void
}) {
  return (
    <button
      type="button"
      aria-label={label}
      title={label}
      disabled={disabled}
      onClick={onClick}
      className={
        'flex size-10 items-center justify-center rounded-field bg-sunken text-fg-2 transition-colors disabled:opacity-40 sm:size-9 ' +
        (danger ? 'hover:bg-danger-soft hover:text-danger-text' : 'hover:bg-line hover:text-fg')
      }
    >
      <Icon className="size-4" aria-hidden />
    </button>
  )
}
