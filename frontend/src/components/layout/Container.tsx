import type { ReactNode } from 'react'
import { cn } from '@/lib/cn'

/** The width public pages keep to, centred, whatever the screen. */
export const CONTAINER = 'mx-auto w-full max-w-6xl px-4 sm:px-8'

/** Content set in the container, with room above and below. */
export function Container({ className, children }: { className?: string; children: ReactNode }) {
  return <div className={cn(CONTAINER, 'py-6 sm:py-8', className)}>{children}</div>
}
