import { Moon, Sun } from 'lucide-react'
import { toggleTheme, useIsDark } from '@/lib/theme'

export function ThemeToggle() {
  const dark = useIsDark()
  const Icon = dark ? Sun : Moon
  return (
    <button
      type="button"
      onClick={toggleTheme}
      aria-label={dark ? 'Switch to the light theme' : 'Switch to the dark theme'}
      className="flex size-9 shrink-0 items-center justify-center rounded-field text-fg-2 hover:bg-sunken hover:text-fg"
    >
      <Icon className="size-4.5" strokeWidth={1.8} aria-hidden />
    </button>
  )
}
