import { useQuery } from '@tanstack/react-query'
import {
  ChartColumn,
  ListChecks,
  LogIn,
  Mail,
  ShieldCheck,
  Users,
  type LucideIcon,
} from 'lucide-react'
import { Link } from 'react-router'
import { api, body, type Schema } from '@/api/client'
import { Card } from '@/components/ui/Card'
import { Loaded } from '@/components/ui/Loaded'
import { roleIcon } from '@/components/ui/RoleBadge'
import { StatusPill } from '@/components/ui/StatusPill'
import { Tile } from '@/components/ui/Tile'
import { roleLabel } from '@/lib/roles'
import { count } from '@/lib/number'
import { ActivityChart } from './ActivityChart'

type Overview = Schema['Overview']

/** How the app is doing, for its administrators. */
export function AdminToday() {
  const overview = useQuery({
    queryKey: ['overview'],
    queryFn: () => body(api.GET('/api/v1/admin/overview')),
  })
  return (
    <Loaded query={overview}>
      {(o) => (
        <>
          <Figures overview={o} />
          <div className="grid gap-4 xl:grid-cols-[2fr_1fr]">
            <Card
              icon={ChartColumn}
              title="Activity"
              description="What was done in the last fourteen days"
            >
              <ActivityChart days={o.days} />
            </Card>
            <Card
              icon={ShieldCheck}
              title="Who does what"
              description="Active users holding each role"
            >
              <Roles roles={o.roles} />
            </Card>
          </div>
        </>
      )}
    </Loaded>
  )
}

const counted = (counts: Overview['jobs'], name: string): number =>
  counts.find((c) => c.name === name)?.count ?? 0

const all = (counts: Overview['jobs']): number => counts.reduce((sum, c) => sum + c.count, 0)

function Figures({ overview: o }: { overview: Overview }) {
  const failedJobs = counted(o.jobs, 'failed')
  const failedEmails = counted(o.emails, 'failed')
  return (
    <div className="grid grid-cols-2 gap-2 sm:gap-4 xl:grid-cols-4">
      <Figure label="Active users" value={o.activeUsers} to="/admin/users?active=yes" icon={Users}>
        {o.inactiveUsers === 0 ? 'Nobody deactivated' : `${String(o.inactiveUsers)} deactivated`}
      </Figure>
      <Figure
        label="Sign-ins today"
        value={o.days.at(-1)?.signIns ?? 0}
        to="/admin/audit?sort=-when"
        icon={LogIn}
      >
        {o.days.reduce((sum, d) => sum + d.signIns, 0)} in the last fourteen days
      </Figure>
      <Figure
        label="Emails"
        value={all(o.emails)}
        to={failedEmails > 0 ? '/admin/emails?status=failed' : '/admin/emails'}
        icon={Mail}
      >
        <Health failed={failedEmails} />
      </Figure>
      <Figure
        label="Background jobs"
        value={all(o.jobs)}
        to={failedJobs > 0 ? '/admin/jobs?status=failed' : '/admin/jobs'}
        icon={ListChecks}
      >
        <Health failed={failedJobs} />
      </Figure>
    </div>
  )
}

function Health({ failed }: { failed: number }) {
  return failed > 0 ? (
    <StatusPill tone="problem">{failed} failed</StatusPill>
  ) : (
    <StatusPill tone="done">None failed</StatusPill>
  )
}

/** One figure, leading to the list it counts. */
function Figure({
  label,
  value,
  to,
  icon,
  children,
}: {
  label: string
  value: number
  to: string
  icon: LucideIcon
  children: React.ReactNode
}) {
  return (
    <Link to={to} className="group flex flex-col gap-3 rounded-card bg-surface p-4 sm:p-5">
      <span className="flex items-start justify-between gap-2">
        <span>
          <span className="block text-[13px] font-medium text-fg-2">{label}</span>
          <span className="block font-display text-[28px] leading-9 font-semibold">
            {count(value)}
          </span>
        </span>
        <Tile icon={icon} className="sm:size-11" />
      </span>
      <span className="flex min-h-6 items-center text-[13px] text-fg-3">{children}</span>
    </Link>
  )
}

/** How many hold each role, longest first. */
function Roles({ roles }: { roles: Overview['roles'] }) {
  const most = Math.max(1, ...roles.map((r) => r.count))
  return (
    <ul className="flex flex-col gap-4">
      {roles.map(({ name, count }) => {
        const icon = roleIcon(name)
        return (
          <li key={name}>
            <Link to={`/admin/users?role=${name}`} className="group flex items-center gap-3">
              <Tile icon={icon} />
              <span className="min-w-0 flex-1">
                <span className="flex justify-between gap-2">
                  <span className="font-medium group-hover:text-accent-text">
                    {roleLabel(name)}
                  </span>
                  <span className="font-semibold tabular-nums">{count}</span>
                </span>
                <span className="mt-1.5 block h-1.5 rounded-field bg-sunken" aria-hidden>
                  <span
                    className="block h-full rounded-field bg-accent"
                    style={{ width: `${String((count / most) * 100)}%` }}
                  />
                </span>
              </span>
            </Link>
          </li>
        )
      })}
    </ul>
  )
}
