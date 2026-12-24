import type { Schema } from '@/api/client'

export type Block = Schema['Block']

/** A kind of block. Its content is in the field of the same name. */
export type Kind = Block['type']

/** What each kind holds. A kind with no field of its own does not compile. */
export type Contents = { [K in Kind]: NonNullable<Block[K]> }

/** What the block holds; undefined if it is not what its type says. */
export const contentOf = (block: Block): Contents[Kind] | undefined =>
  block[block.type] ?? undefined
