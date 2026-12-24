import { useState } from 'react'
import { useMutation, useQuery } from '@tanstack/react-query'
import {
  CalendarPlus,
  Clock,
  KeyRound,
  LockKeyhole,
  ShieldCheck,
  UserCheck,
  UserX,
  VenetianMask,
} from 'lucide-react'
import { useParams } from 'react-router'
import { api, body, type Schema } from '@/api/client'
import { fieldError } from '@/api/query-client'
import { Button } from '@/components/ui/Button'
import { Card } from '@/components/ui/Card'
import { Detail } from '@/components/ui/Detail'
import { Loaded } from '@/components/ui/Loaded'
import { Back } from '@/components/ui/PageHeader'
import { StatusPill } from '@/components/ui/StatusPill'
import { toast } from '@/components/ui/toast'
import { ProfileCard } from '@/features/account/ProfileCard'
import { dayOf, when } from '@/lib/date'
import { RoleChoice } from './RoleChoice'
import { useUserActions } from './userActions'

type User = Schema['User']

export function UserPage() {
  const { id = '' } = useParams()
  const user = useQuery({
    queryKey: ['users', id],
    queryFn: () => body(api.GET('/api/v1/admin/users/{id}', { params: { path: { id } } })),
  })
  return <Loaded query={user}>{(u) => <Details key={u.roles.join()} user={u} />}</Loaded>
}

function Details({ user }: { user: User }) {
  const params = { path: { id: user.id } }
  const [roles, setRoles] = useState<string[]>(user.roles)
  const changed = [...roles].sort().join() !== [...user.roles].sort().join()

  const saveRoles = useMutation({
    mutationFn: () => body(api.PUT('/api/v1/admin/users/{id}/roles', { params, body: { roles } })),
    onSuccess: () => {
      toast('Roles saved.')
    },
  })
  const { ask, dialog, activate, sendLink } = useUserActions()
  return (
    <div className="flex flex-col gap-5">
      <div className="-mb-5">
        <Back to="/admin/users" label="Users" />
      </div>
      <ProfileCard
        isTitle
        name={user.name}
        email={user.email}
        roles={user.roles}
        status={
          user.active ? (
            <StatusPill tone="done">Active</StatusPill>
          ) : (
            <StatusPill tone="neutral">Deactivated</StatusPill>
          )
        }
        actions={
          <>
            {user.can.impersonate && (
              <Button
                variant="outline"
                onClick={() => {
                  ask('impersonate', user)
                }}
              >
                <VenetianMask className="size-4 text-fg-3" aria-hidden />
                Act as this person
              </Button>
            )}
            {user.can.sendPassword && (
              <Button
                variant="outline"
                disabled={sendLink.isPending}
                onClick={() => {
                  sendLink.mutate(user)
                }}
              >
                <KeyRound className="size-4 text-fg-3" aria-hidden />
                Send a password link
              </Button>
            )}
            {!user.active && (
              <Button
                disabled={activate.isPending}
                onClick={() => {
                  activate.mutate({ user, active: true })
                }}
              >
                <UserCheck className="size-4" aria-hidden />
                Activate
              </Button>
            )}
            {user.active && user.can.deactivate && (
              <Button
                variant="dangerOutline"
                onClick={() => {
                  ask('deactivate', user)
                }}
              >
                <UserX className="size-4" aria-hidden />
                Deactivate
              </Button>
            )}
          </>
        }
      >
        <Detail icon={Clock} label="Last signed in">
          {when(user.lastSignInAt) || 'Never'}
        </Detail>
        <Detail icon={CalendarPlus} label="Account created">
          {dayOf(user.createdAt)}
        </Detail>
        <Detail icon={LockKeyhole} label="Password">
          {user.hasPassword ? 'Set' : 'Not set yet'}
        </Detail>
      </ProfileCard>
      <Card
        icon={ShieldCheck}
        title="Roles"
        description="What they may do. Choose as many as they need."
      >
        <form
          className="flex flex-col gap-4"
          onSubmit={(e) => {
            e.preventDefault()
            saveRoles.mutate()
          }}
        >
          <RoleChoice
            roles={roles}
            onChange={setRoles}
            error={fieldError(saveRoles.error, 'roles')}
            disabled={!user.can.changeRoles}
          />
          <Button type="submit" className="self-start" disabled={!changed || saveRoles.isPending}>
            Save roles
          </Button>
        </form>
      </Card>
      {dialog}
    </div>
  )
}
