import {
  Globe,
  History,
  LayoutDashboard,
  ListChecks,
  Mail,
  MessagesSquare,
  Plug,
  Settings,
  Users,
  VenetianMask,
  type LucideIcon,
} from 'lucide-react'
import type { Operation } from '@/auth/can'

export interface Item {
  /** The operation the page is for: the item is left out of the menu of anyone who may not call it. */
  needs?: Operation
  to: string
  label: string
  icon: LucideIcon
  /** Shown in the bar along the bottom of a phone. */
  bar?: boolean
}

interface Section {
  name: string
  items: Item[]
}

/** The menu. A new feature adds its line here. */
const MENU: Section[] = [
  {
    name: 'Work',
    items: [
      { to: '/app', label: 'Dashboard', icon: LayoutDashboard, bar: true },
      {
        to: '/app/tickets',
        needs: 'listTickets',
        label: 'Tickets',
        icon: MessagesSquare,
        bar: true,
      },
      { to: '/app/website', needs: 'listPages', label: 'Website', icon: Globe, bar: true },
      // make feature adds a page above this line.
    ],
  },
  {
    name: 'Administration',
    items: [
      { to: '/admin/users', needs: 'listUsers', label: 'Users', icon: Users },
      { to: '/admin/settings', needs: 'listSettings', label: 'Settings', icon: Settings },
      { to: '/admin/jobs', needs: 'listJobs', label: 'Jobs', icon: ListChecks },
      { to: '/admin/emails', needs: 'listEmails', label: 'Emails', icon: Mail },
      { to: '/admin/audit', needs: 'searchAudit', label: 'Audit log', icon: History },
      {
        to: '/admin/impersonations',
        needs: 'listImpersonations',
        label: 'Impersonations',
        icon: VenetianMask,
      },
      { to: '/admin/connections', needs: 'checkConnections', label: 'Connections', icon: Plug },
    ],
  },
]

/** The sections someone sees, with only the pages they may use. */
export const sections = ({ can }: { can: string[] }): Section[] =>
  MENU.map((section) => ({
    ...section,
    items: section.items.filter((i) => !i.needs || can.includes(i.needs)),
  })).filter((section) => section.items.length > 0)

/** What the page at an address is for, or a page under it; undefined for one not in the menu. */
export const neededAt = (path: string): Operation | undefined =>
  MENU.flatMap((section) => section.items).find((i) => i.needs && `${path}/`.startsWith(`${i.to}/`))
    ?.needs
