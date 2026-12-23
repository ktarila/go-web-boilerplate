import { Moon, Sun } from 'lucide-react'
import { cn } from '@/lib/cn'
import { toggleTheme, useIsDark } from '@/lib/theme'

/** Light or dark, side by side. It sits on the panel. */
export function ThemeChoice() {
  const isDark = useIsDark()
  return (
    <div
      role="group"
      aria-label="Theme"
      className="grid grid-cols-2 rounded-field bg-panel-2 p-0.5"
    >
      {([false, true] as const).map((dark) => {
        const Icon = dark ? Moon : Sun
        return (
          <button
            key={String(dark)}
            type="button"
            aria-pressed={dark === isDark}
            onClick={() => {
              if (dark !== isDark) toggleTheme()
            }}
            className={cn(
              'flex h-10 items-center justify-center gap-1.5 rounded-field text-[13px] font-semibold lg:h-8',
              dark === isDark
                ? 'bg-on-panel text-on-bright'
                : 'text-panel-muted hover:text-on-panel',
            )}
          >
            <Icon className="size-4" strokeWidth={2} aria-hidden />
            {dark ? 'Dark' : 'Light'}
          </button>
        )
      })}
    </div>
  )
}
