import { Fragment, useState, type ReactNode } from 'react'
import { useNavigate, useSearchParams } from 'react-router'
import {
  ArrowDown,
  ArrowUp,
  ChevronDown,
  ChevronLeft,
  ChevronRight,
  ChevronsUpDown,
  ChevronUp,
} from 'lucide-react'
import { cn } from '@/lib/cn'
import { Action, Actions } from './Action'
import { Button } from './Button'
import { Combobox } from './Combobox'
import { EmptyState } from './EmptyState'
import { useFilters } from './filters'

export interface Column<T> {
  head: string
  cell: (row: T) => ReactNode
  /** The API's name for sorting by this column, if it can. */
  sort?: string
}

interface Page {
  page: number
  size: number
  total: number
  /** The list's own prefix in the URL, if it is not the page's only one. */
  prefix?: string
}

/**
 * A list, for inside a ListCard. Given the page it is on, it can be sorted and
 * paged, both kept in the URL. Where there is little room, as on a phone, each
 * row is a block of its own, so nothing needs scrolling sideways.
 */
export function Table<T>({
  label,
  columns,
  rows,
  rowKey,
  empty,
  page: given,
  actions,
  details,
  rowName,
  rowTo,
}: {
  label: string
  columns: Column<T>[]
  rows: T[]
  rowKey: (row: T) => string | number
  empty: string
  /** Where the rows are in a longer list. Without it, they are the whole list. */
  page?: Page | undefined
  /** The icons at the end of a row, each an Action. */
  actions?: (row: T) => ReactNode
  /** What a row opens to show, or nothing. */
  details?: (row: T) => ReactNode
  /** What to call a row when offering its details. */
  rowName?: (row: T) => string
  /** Where clicking the row (not a button or link in it) goes. */
  rowTo?: (row: T) => string
}) {
  const navigate = useNavigate()
  const { sort, set, page: at, size } = useFilters()
  const [open, setOpen] = useState<string | number | null>(null)
  // The whole list, so it is paged here.
  const here = { page: at, size: size || 25, total: rows.length }
  const page = given ?? here
  const shown = given ? rows : rows.slice((here.page - 1) * here.size, here.page * here.size)
  const all =
    actions || details
      ? [
          ...columns,
          {
            head: 'Actions',
            cell: (row: T) => (
              <Actions always={open === rowKey(row)}>
                {actions?.(row)}
                {details?.(row) && (
                  <Action
                    icon={open === rowKey(row) ? ChevronUp : ChevronDown}
                    label={open === rowKey(row) ? 'Hide details' : 'Show details'}
                    tone="gray"
                    on={rowName?.(row) ?? ''}
                    expanded={open === rowKey(row)}
                    onClick={() => {
                      setOpen(open === rowKey(row) ? null : rowKey(row))
                    }}
                  />
                )}
              </Actions>
            ),
          },
        ]
      : columns
  const sortable = given ? columns.filter((c) => c.sort) : []
  return (
    // Laid out by the room it has, whatever the screen: the sidebar takes some.
    <div className="@container">
      {shown.length > 0 && sortable.length > 0 && (
        <div className="px-3 pt-3 @4xl:hidden">
          <Combobox
            label="Sort by"
            aria-label="Sort by"
            className={CHOICE}
            value={sort}
            onChange={(value) => {
              set('sort', value)
            }}
            options={[
              { value: '', label: 'Sort: usual order' },
              ...sortable.flatMap(({ head, sort: by = '' }) => [
                { value: by, label: `${head}, ascending` },
                { value: `-${by}`, label: `${head}, descending` },
              ]),
            ]}
          />
        </div>
      )}
      {shown.length === 0 ? (
        <EmptyState
          title={page.page > 1 ? 'Nothing on this page' : empty}
          action={
            page.page > 1 && (
              <Button
                variant="outline"
                onClick={() => {
                  set('page', '')
                }}
              >
                Go to the first page
              </Button>
            )
          }
        />
      ) : (
        <table aria-label={label} className="block w-full text-left text-sm @4xl:table">
          <thead className="hidden @4xl:table-header-group">
            <tr>
              {all.map(({ head, sort: by }: Column<T>) => {
                const order =
                  !given || !by ? null : sort === by ? 'up' : sort === `-${by}` ? 'down' : 'none'
                const Icon =
                  order === 'up' ? ArrowUp : order === 'down' ? ArrowDown : ChevronsUpDown
                return (
                  <th
                    key={head}
                    scope="col"
                    aria-sort={
                      order === 'up' ? 'ascending' : order === 'down' ? 'descending' : undefined
                    }
                    className={cn(
                      'z-1 h-9 bg-raised px-2 text-xs font-semibold text-fg-2 first:pl-5 last:pr-5 lg:sticky lg:top-14',
                      head === 'Actions' && 'w-px text-right',
                    )}
                  >
                    {by && order ? (
                      <button
                        type="button"
                        onClick={() => {
                          set('sort', order === 'none' ? by : order === 'up' ? `-${by}` : '')
                        }}
                        className={cn(
                          '-mx-2 flex items-center gap-1 rounded-field px-2 py-1 hover:bg-sunken hover:text-fg',
                          order !== 'none' && 'text-accent-text',
                        )}
                      >
                        {head}
                        <Icon
                          className={cn('size-3.5 shrink-0', order === 'none' && 'opacity-50')}
                          aria-hidden
                        />
                      </button>
                    ) : (
                      head
                    )}
                  </th>
                )
              })}
            </tr>
          </thead>
          <tbody className="grid gap-2 p-3 @4xl:table-row-group @4xl:p-0">
            {shown.map((row) => (
              <Fragment key={rowKey(row)}>
                <tr
                  onClick={
                    rowTo
                      ? (e) => {
                          if ((e.target as HTMLElement).closest('a,button,input,select')) return
                          void navigate(rowTo(row))
                        }
                      : undefined
                  }
                  className={cn(
                    rowTo && 'cursor-pointer',
                    'group relative grid grid-cols-2 gap-x-4 @xl:grid-cols-4 gap-y-3 rounded-field bg-raised p-4 transition-colors duration-200 @4xl:rounded-none @4xl:border-0 @4xl:border-t @4xl:border-line @4xl:bg-transparent hover:bg-sunken/60 @4xl:table-row',
                    open === rowKey(row) && '@4xl:bg-raised',
                  )}
                >
                  {all.map(({ head, cell }, i) => (
                    <td
                      key={head}
                      className={cn(
                        'block min-w-0 align-middle break-words @max-4xl:has-[>div:empty]:hidden @max-4xl:has-[>div>div:empty]:hidden @4xl:table-cell @4xl:h-13 @4xl:px-2 @4xl:py-2.5 @4xl:first:pl-5 @4xl:last:pr-5',
                        i === 0 && 'col-span-full',
                        // On a phone, what opens a row goes in its corner, and what is done
                        // to it along the bottom.
                        head === 'Actions'
                          ? actions
                            ? 'col-span-full -mx-4 mt-1 -mb-4 rounded-b-card border-t border-line px-2 py-1 @4xl:border-0'
                            : '@max-4xl:absolute @max-4xl:top-2 @max-4xl:right-2'
                          : i === 0 && !actions && details && '@max-4xl:pr-10',
                      )}
                    >
                      {i > 0 && head !== 'Actions' && (
                        <span className="mb-0.5 block text-xs text-fg-3 @4xl:hidden">{head}</span>
                      )}
                      <div
                        className={cn(
                          'wrap-anywhere',
                          i === 0 ? 'min-w-0 @4xl:min-w-48' : 'min-w-0',
                          "@4xl:empty:text-fg-3 @4xl:empty:before:content-['–']",
                        )}
                      >
                        {cell(row)}
                      </div>
                    </td>
                  ))}
                </tr>
                {details && open === rowKey(row) && (
                  <tr className="block rounded-card bg-raised @4xl:table-row @4xl:rounded-none">
                    <td colSpan={all.length} className="block p-4 @4xl:table-cell @4xl:px-6">
                      {details(row)}
                    </td>
                  </tr>
                )}
              </Fragment>
            ))}
          </tbody>
        </table>
      )}
      {shown.length > 0 && <Pager {...page} />}
    </div>
  )
}

const CHOICE =
  'h-11 w-full rounded-field border border-line-strong bg-surface px-3.5 sm:h-9 sm:text-[13px]'

const SIZES = ['10', '25', '50', '100']

/** The pages to offer: the first, the last, and those around this one. 0 is a gap. */
export const pageNumbers = (page: number, last: number): number[] => {
  const near = [1, page - 1, page, page + 1, last].filter((n) => n >= 1 && n <= last)
  const out: number[] = []
  for (const n of [...new Set(near)].sort((a, b) => a - b)) {
    const before = out.at(-1) ?? 0
    if (n === before + 2) out.push(n - 1)
    else if (n > before + 2) out.push(0)
    out.push(n)
  }
  return out
}

const STEP =
  'flex size-11 items-center justify-center rounded-field text-[13px] font-semibold tabular-nums transition-colors hover:bg-sunken disabled:cursor-not-allowed disabled:opacity-50 sm:size-9'

export function Pager({ page, size, total, prefix = '' }: Page) {
  const { set } = useFilters(prefix)
  const [, setParams] = useSearchParams()
  const go = (to: number) => () => {
    setParams((params) => {
      params.set(`${prefix}page`, String(to))
      return params
    })
  }
  const last = Math.ceil(total / size)
  return (
    <div className="flex flex-wrap items-center justify-between gap-x-6 gap-y-3 border-t border-line px-4 py-3 text-[13px] text-fg-3 sm:px-5">
      <div className="flex flex-wrap items-center gap-x-6 gap-y-3 max-sm:w-full max-sm:justify-between">
        <span>
          {(page - 1) * size + 1}–{Math.min(page * size, total)} of {total}
        </span>
        {SIZES.includes(String(size)) && (
          <span className="flex items-center gap-2">
            Rows
            <span className="w-20 text-fg">
              <Combobox
                label="Rows on a page"
                aria-label="Rows on a page"
                className={CHOICE}
                value={String(size)}
                onChange={(value) => {
                  set(`${prefix}size`, value)
                }}
                options={SIZES.map((n) => ({ value: n, label: n }))}
              />
            </span>
          </span>
        )}
      </div>
      <nav
        aria-label="Pages"
        className="flex flex-wrap items-center gap-1 text-fg max-sm:w-full max-sm:justify-center"
      >
        <button
          type="button"
          aria-label="Previous page"
          disabled={page <= 1}
          onClick={go(page - 1)}
          className={STEP}
        >
          <ChevronLeft className="size-4" aria-hidden />
        </button>
        {pageNumbers(page, last).map((n, i) =>
          n === 0 ? (
            <span key={`gap${String(i)}`} className="px-1">
              …
            </span>
          ) : (
            <button
              key={n}
              type="button"
              aria-label={`Page ${String(n)}`}
              aria-current={n === page ? 'page' : undefined}
              onClick={go(n)}
              className={cn(STEP, n === page && 'bg-ink text-on-ink hover:bg-ink')}
            >
              {n}
            </button>
          ),
        )}
        <button
          type="button"
          aria-label="Next page"
          disabled={page >= last}
          onClick={go(page + 1)}
          className={STEP}
        >
          <ChevronRight className="size-4" aria-hidden />
        </button>
      </nav>
    </div>
  )
}
