import { useId } from 'react'
import { Check } from 'lucide-react'
import { roleIcon } from '@/components/ui/RoleBadge'
import { Tile } from '@/components/ui/Tile'
import { ROLES } from '@/lib/roles'

/** Someone's roles: a card for each, all of which is the tick box. */
export function RoleChoice({
  roles,
  onChange,
  error,
  disabled,
}: {
  roles: string[]
  onChange: (roles: string[]) => void
  error?: string | undefined
  disabled?: boolean
}) {
  const id = useId()
  return (
    <fieldset
      className="grid gap-3 sm:grid-cols-2"
      disabled={disabled}
      {...(error && { 'aria-describedby': `${id}-error` })}
    >
      <legend className="sr-only">Roles</legend>
      {error && (
        <p id={`${id}-error`} role="alert" className="text-[13px] text-danger-text sm:col-span-2">
          {error}
        </p>
      )}
      {ROLES.map(([name, label, hint]) => {
        const icon = roleIcon(name)
        return (
          <div
            key={name}
            className="group relative flex items-start gap-3 rounded-field border border-line-strong bg-surface p-3 transition-colors has-checked:border-accent has-checked:bg-accent-soft has-disabled:opacity-60 has-[:focus-visible]:ring-3 has-[:focus-visible]:ring-accent/30 hover:border-accent"
          >
            <input
              type="checkbox"
              id={`${id}-${name}`}
              aria-describedby={`${id}-${name}-note`}
              checked={roles.includes(name)}
              onChange={(e) => {
                onChange(e.target.checked ? [...roles, name] : roles.filter((r) => r !== name))
              }}
              className="absolute inset-0 z-1 size-full cursor-pointer opacity-0 disabled:cursor-not-allowed"
            />
            <Tile icon={icon} />
            <div className="min-w-0 flex-1">
              <label htmlFor={`${id}-${name}`} className="text-[13px] font-semibold">
                {label}
              </label>
              <p id={`${id}-${name}-note`} className="text-xs text-fg-3">
                {hint}
              </p>
            </div>
            <span
              aria-hidden
              className="flex size-5 shrink-0 items-center justify-center rounded-field border border-line-strong text-transparent group-has-checked:border-accent group-has-checked:bg-accent group-has-checked:text-on-accent"
            >
              <Check className="size-3" strokeWidth={3} />
            </span>
          </div>
        )
      })}
    </fieldset>
  )
}
