import type { ReactNode } from 'react'
import type { UseQueryResult } from '@tanstack/react-query'
import { message } from '@/api/query-client'
import { Alert } from './Alert'
import { Loading } from './Loading'

/** What a query brought, once it has. */
export function Loaded<T>({
  query,
  children,
}: {
  query: UseQueryResult<T>
  children: (data: T) => ReactNode
}) {
  if (query.data !== undefined) return children(query.data)
  if (query.error) return <Alert tone="error">{message(query.error)}</Alert>
  return <Loading />
}
