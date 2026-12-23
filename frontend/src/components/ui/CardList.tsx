import type { ReactNode } from 'react'
import { Link, useNavigate } from 'react-router'
import { cn } from '@/lib/cn'
import { Actions } from './Action'
import { Button } from './Button'
import { EmptyState } from './EmptyState'
import { useFilters } from './filters'
import { Pager } from './Table'

/** What a card shows. Everything but the title is optional. */
export interface CardParts {
  /** Small tags above the title: a reference, a kind, a status. */
  tags?: ReactNode | undefined
  title: ReactNode
  /** The words under the title: what the thing is. */
  description?: ReactNode | undefined
  /** Short facts along the bottom, each a label and a value. Empty ones are left out. */
  facts?: [label: string, value: ReactNode][] | undefined
  /** A status at the top right, such as a pill. */
  status?: ReactNode | undefined
  /** Buttons or icons at the foot. Icons from Action are shown, not hidden until hover. */
  actions?: ReactNode | undefined
}

/**
 * A list of cards, for inside a ListCard: the same list as a Table, for things
 * a person reads rather than compares. Paged in the URL as Table is.
 */
export function CardList<T>({
  label,
  rows,
  rowKey,
  card,
  empty,
  rowTo,
  page: given,
}: {
  label: string
  rows: T[]
  rowKey: (row: T) => string | number
  card: (row: T) => CardParts
  empty: string
  /** Where clicking the card (not a button or link in it) goes. */
  rowTo?: (row: T) => string
  /** Where the rows are in a longer list. Without it, they are the whole list. */
  page?: { page: number; size: number; total: number; prefix?: string } | undefined
}) {
  const navigate = useNavigate()
  const { page: at, size, set } = useFilters(given?.prefix)
  const here = { page: at, size: size || 25, total: rows.length }
  const page = given ?? here
  const shown = given ? rows : rows.slice((here.page - 1) * here.size, here.page * here.size)
  if (shown.length === 0) {
    return (
      <EmptyState
        title={page.page > 1 ? 'Nothing on this page' : empty}
        action={
          page.page > 1 && (
            <Button
              variant="outline"
              onClick={() => {
                set(`${given?.prefix ?? ''}page`, '')
              }}
            >
              Go to the first page
            </Button>
          )
        }
      />
    )
  }
  return (
    <div className="@container">
      <ul aria-label={label} className="grid gap-2 p-3 sm:p-4">
        {shown.map((row) => {
          const c = card(row)
          return (
            <li key={rowKey(row)}>
              {/* Clicking is for the pointer; the title is a link for the keyboard. */}
              {/* eslint-disable-next-line jsx-a11y/click-events-have-key-events, jsx-a11y/no-noninteractive-element-interactions */}
              <article
                onClick={
                  rowTo
                    ? (e) => {
                        if ((e.target as HTMLElement).closest('a,button,input,select')) return
                        void navigate(rowTo(row))
                      }
                    : undefined
                }
                className={cn(
                  'flex w-full min-w-0 flex-col gap-4 rounded-field bg-raised p-4 hover:bg-sunken transition-colors @3xl:flex-row @3xl:items-center @3xl:gap-6',
                  rowTo && 'cursor-pointer',
                )}
              >
                <div className="min-w-0 flex-1">
                  {c.tags && (
                    <div className="mb-2 flex min-w-0 flex-wrap items-center gap-2 text-xs text-fg-3">
                      {c.tags}
                    </div>
                  )}
                  <h3 className="text-[15px] leading-snug font-semibold wrap-anywhere max-sm:line-clamp-3 sm:text-[17px]">
                    {rowTo ? (
                      <Link to={rowTo(row)} className="hover:text-accent-text hover:underline">
                        {c.title}
                      </Link>
                    ) : (
                      c.title
                    )}
                  </h3>
                  {c.description && (
                    <p className="mt-1 text-[14px] text-fg-2 wrap-anywhere">{c.description}</p>
                  )}
                </div>
                {c.facts && c.facts.length > 0 && (
                  <dl className="grid shrink-0 grid-cols-2 gap-x-6 gap-y-2 border-t border-line pt-3 text-[13px] @3xl:flex @3xl:max-w-[46%] @3xl:flex-wrap @3xl:border-t-0 @3xl:border-l @3xl:pt-0 @3xl:pl-6">
                    {c.facts.map(([k, v]) => (
                      <div key={k} className="min-w-0 @3xl:min-w-28">
                        <dt className="text-xs text-fg-3">{k}</dt>
                        <dd className="font-medium wrap-anywhere">{v}</dd>
                      </div>
                    ))}
                  </dl>
                )}
                {(c.status ?? c.actions) && (
                  <div className="flex shrink-0 items-center justify-between gap-3 @3xl:w-40 @3xl:flex-col @3xl:items-end">
                    {c.status}
                    {c.actions && <Actions always>{c.actions}</Actions>}
                  </div>
                )}
              </article>
            </li>
          )
        })}
      </ul>
      <Pager {...page} />
    </div>
  )
}

/** A small grey tag, such as a reference number. */
export function Tag({ children }: { children: ReactNode }) {
  return (
    <span className="rounded-field bg-sunken px-2 py-0.5 font-semibold tracking-wide text-fg-2">
      {children}
    </span>
  )
}
