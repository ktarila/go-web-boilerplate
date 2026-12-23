import type { ButtonHTMLAttributes, Ref } from 'react'
import { cn } from '@/lib/cn'

const VARIANT = {
  primary: 'bg-accent text-on-accent hover:bg-accent-strong',
  secondary: 'bg-sunken text-fg hover:bg-line',
  outline: 'border border-line-strong text-fg hover:border-accent-text hover:text-accent-text',
  ghost: 'text-fg-2 hover:bg-sunken hover:text-fg',
  danger: 'bg-danger text-on-danger hover:bg-danger-text',
  dangerOutline: 'border border-danger-text text-danger-text hover:bg-danger-soft',
} as const

export type ButtonVariant = keyof typeof VARIANT

/** How a button looks, for a link that should look like one. */
export const buttonClass = (variant: ButtonVariant = 'primary', className?: string): string =>
  cn(
    'inline-flex h-11 items-center justify-center gap-2 rounded-field px-4 text-sm font-semibold whitespace-nowrap transition-colors disabled:pointer-events-none disabled:opacity-50 sm:h-9.5',
    VARIANT[variant],
    className,
  )

interface ButtonProps extends ButtonHTMLAttributes<HTMLButtonElement> {
  variant?: ButtonVariant
  ref?: Ref<HTMLButtonElement>
}

/** Not a submit button unless it says so. */
export function Button({ variant, className, type = 'button', ...props }: ButtonProps) {
  return <button type={type} className={buttonClass(variant, className)} {...props} />
}
