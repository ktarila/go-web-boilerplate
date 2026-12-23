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

/** Only the filters that are set, for a query string. */
export const given = <T extends Record<string, unknown>>(all: T): Partial<T> =>
  Object.fromEntries(Object.entries(all).filter(([, v]) => v !== '' && v !== 0)) as Partial<T>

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
