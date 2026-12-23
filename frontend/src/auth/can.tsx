import type { ReactNode } from 'react'
import type { operations } from '@/api/schema'
import { useMe } from './me'

/** An operation of the API, by the operationId in the API document. */
export type Operation = keyof operations

/**
 * Whether the signed-in person's roles let them call an operation, so a page
 * can leave out a link or button that would only be refused. The server says:
 * it is the same list that guards the route. What a rule decides about one
 * record is in that record's own `can`.
 */
export const useCan = (op: Operation): boolean => useMe().can.includes(op)

/** Shows its children only to someone who may call the operation. */
export function Can({ op, children }: { op: Operation; children: ReactNode }) {
  return useCan(op) ? children : null
}
