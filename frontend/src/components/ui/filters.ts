import { useEffect, useState } from 'react'
import { useSearchParams } from 'react-router'

/** A list's filters, kept in the URL so that Back and a shared link work. */
export const useFilters = (
  /** For a second list on a page: its search, page and size are kept under this. */
  prefix = '',
) => {
  const [params, setParams] = useSearchParams()
  return {
    get: (name: string): string => params.get(name) ?? '',
    sort: params.get('sort') ?? '',
    size: Number(params.get(`${prefix}size`)) || 0,
    page: Math.max(1, Number(params.get(`${prefix}page`)) || 1),
    /**
     * Any change of filter goes back to the first page. Filters that change
     * together go in `also`: two calls in a row would keep only the last.
     */
    set: (name: string, value: string, also: Record<string, string> = {}) => {
      setParams(
        (now) => {
          for (const [key, v] of Object.entries({ [name]: value, ...also })) {
            if (v) now.set(key, v)
            else now.delete(key)
          }
          now.delete(`${prefix}page`)
          return now
        },
        { replace: true },
      )
    },
  }
}

/** The filters that are set, without the undefined that exact types refuse. */
type Given<T> = { [K in keyof T]?: Exclude<T[K], undefined> }

/**
 * Only the filters that are set. A list page makes one of these, and uses it
 * for its query key, its request and its spreadsheet, so all three agree.
 */
export const given = <T extends Record<string, unknown>>(all: T): Given<T> =>
  Object.fromEntries(
    Object.entries(all).filter(([, v]) => v !== '' && v !== 0 && v !== undefined),
  ) as Given<T>

/** A yes or no kept in the address; undefined when neither is chosen. */
export const yesNo = (value: string): boolean | undefined =>
  value === '' ? undefined : value === 'yes'

/** A list's query as its spreadsheet is asked for: every page of it, in words. */
export const forExport = (query: Record<string, unknown>): Record<string, string> =>
  Object.fromEntries(
    Object.entries(query)
      .filter(([name]) => name !== 'page' && name !== 'size')
      .map(([name, value]) => [name, String(value)]),
  )

/** A value once it has stopped changing. */
export const useSettled = (value: string, ms = 300): string => {
  const [settled, setSettled] = useState(value)
  useEffect(() => {
    const timer = setTimeout(setSettled, ms, value)
    return () => {
      clearTimeout(timer)
    }
  }, [value, ms])
  return settled
}
