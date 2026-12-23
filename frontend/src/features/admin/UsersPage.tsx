import { keepPreviousData, useQuery } from '@tanstack/react-query'
import { Eye, KeyRound, UserCheck, UserPlus, UserX, VenetianMask } from 'lucide-react'
import { Link } from 'react-router'
import { api, body } from '@/api/client'
import { Action } from '@/components/ui/Action'
import { Avatar } from '@/components/ui/Avatar'
import { buttonClass } from '@/components/ui/Button'
import { ListCard } from '@/components/ui/Card'
import { SelectField } from '@/components/ui/Field'
import { ExportButton, Exports } from '@/components/ui/Exports'
import { Loaded } from '@/components/ui/Loaded'
import { PageHeader } from '@/components/ui/PageHeader'
import { RoleBadge } from '@/components/ui/RoleBadge'
import { Segments } from '@/components/ui/Segments'
import { When } from '@/components/ui/When'
import { SearchField } from '@/components/ui/SearchField'
import { StatusPill } from '@/components/ui/StatusPill'
import { Table } from '@/components/ui/Table'
import { given, useFilters } from '@/components/ui/filters'
import { ROLES } from '@/lib/roles'
import { useUserActions } from './userActions'

export function UsersPage() {
  const { get, set, page, size, sort } = useFilters()
  const { ask, dialog, activate, sendLink } = useUserActions()
  const [search, role, active] = [get('search'), get('role'), get('active')]
  const users = useQuery({
    queryKey: ['users', 'list', search, role, active, page, size, sort],
    queryFn: () =>
      body(
        api.GET('/api/v1/admin/users', {
          params: {
            query: {
              ...given({ search, role, page, size, sort: sort as 'name' }),
              ...(active && { active: active === 'yes' }),
            },
          },
        }),
      ),
    placeholderData: keepPreviousData,
  })
  return (
    <div className="flex flex-col gap-4">
      <PageHeader
        title="Users"
        description="Everyone with an account, and what they may do"
        actions={
          <>
            <ExportButton kind="users" filters={{ search, role, active, sort }} />
            <Link to="/admin/users/add" className={buttonClass()}>
              <UserPlus className="size-4" aria-hidden />
              Add a user
            </Link>
          </>
        }
      />
      <Exports kind="users" />
      <ListCard
        filters={
          <>
            <SearchField label="Search" placeholder="Name or email" />
            <div className="w-48 max-sm:w-full">
              <SelectField
                labelAt="hidden"
                label="Role"
                value={role}
                onChange={(value) => {
                  set('role', value)
                }}
                options={[
                  { value: '', label: 'Any role' },
                  ...ROLES.map(([name, label]) => ({ value: name, label })),
                ]}
              />
            </div>
            <Segments
              label="State"
              value={active}
              onChange={(value) => {
                set('active', value)
              }}
              options={[
                { value: '', label: 'All' },
                { value: 'yes', label: 'Active' },
                { value: 'no', label: 'Deactivated' },
              ]}
            />
          </>
        }
      >
        <Loaded query={users}>
          {(list) => (
            <Table
              label="Users"
              rows={list.items}
              page={list}
              rowKey={(u) => u.id}
              empty="No users found"
              actions={(u) => (
                <>
                  <Action
                    icon={Eye}
                    label="View"
                    tone="blue"
                    on={u.name}
                    to={`/admin/users/${u.id}`}
                  />
                  {u.can.impersonate && (
                    <Action
                      icon={VenetianMask}
                      label="Act as"
                      tone="green"
                      on={u.name}
                      onClick={() => {
                        ask('impersonate', u)
                      }}
                    />
                  )}
                  {u.can.sendPassword && (
                    <Action
                      icon={KeyRound}
                      label="Send a password link"
                      tone="gold"
                      on={u.name}
                      disabled={sendLink.isPending}
                      onClick={() => {
                        sendLink.mutate(u)
                      }}
                    />
                  )}
                  {!u.active && (
                    <Action
                      icon={UserCheck}
                      label="Activate"
                      tone="green"
                      on={u.name}
                      disabled={activate.isPending}
                      onClick={() => {
                        activate.mutate({ user: u, active: true })
                      }}
                    />
                  )}
                  {u.active && u.can.deactivate && (
                    <Action
                      icon={UserX}
                      tone="red"
                      label="Deactivate"
                      on={u.name}
                      onClick={() => {
                        ask('deactivate', u)
                      }}
                    />
                  )}
                </>
              )}
              columns={[
                {
                  head: 'Name',
                  sort: 'name',
                  cell: (u) => (
                    <div className="flex items-center gap-3">
                      <Avatar name={u.name} />
                      <div className="min-w-0">
                        <Link
                          to={`/admin/users/${u.id}`}
                          className="font-semibold hover:text-accent-text hover:underline"
                        >
                          {u.name}
                        </Link>
                        <div className="text-[13px] text-fg-3">{u.email}</div>
                      </div>
                    </div>
                  ),
                },
                {
                  head: 'Roles',
                  cell: (u) =>
                    u.roles.length > 0 && (
                      <div className="flex flex-wrap gap-1">
                        {u.roles.map((r) => (
                          <RoleBadge key={r} role={r} />
                        ))}
                      </div>
                    ),
                },
                {
                  head: 'State',
                  sort: 'state',
                  cell: (u) =>
                    u.active ? (
                      <StatusPill tone="done">Active</StatusPill>
                    ) : (
                      <StatusPill tone="neutral">Deactivated</StatusPill>
                    ),
                },
                {
                  head: 'Last signed in',
                  sort: 'signedIn',
                  cell: (u) =>
                    u.lastSignInAt ? (
                      <When at={u.lastSignInAt} />
                    ) : (
                      <span className="text-fg-3">Never</span>
                    ),
                },
              ]}
            />
          )}
        </Loaded>
      </ListCard>
      {dialog}
    </div>
  )
}
