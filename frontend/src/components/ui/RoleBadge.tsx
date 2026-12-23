import { Headset, Newspaper, ShieldCheck, UserRound, type LucideIcon } from 'lucide-react'
import { roleLabel } from '@/lib/roles'

/** Each role's icon, wherever it appears. */
const ICONS: Record<string, LucideIcon> = {
  admin: ShieldCheck,
  editor: Newspaper,
  agent: Headset,
}

export const roleIcon = (role: string): LucideIcon => ICONS[role] ?? UserRound

export function RoleBadge({ role }: { role: string }) {
  const Icon = ICONS[role] ?? UserRound
  return (
    <span className="inline-flex h-6 items-center gap-1.5 rounded-field bg-sunken px-2 text-xs font-medium whitespace-nowrap text-fg-2">
      <Icon className="size-3.5" strokeWidth={2} aria-hidden />
      {roleLabel(role)}
    </span>
  )
}
