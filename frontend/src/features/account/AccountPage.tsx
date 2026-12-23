import { useState } from 'react'
import { useMutation } from '@tanstack/react-query'
import { LockKeyhole } from 'lucide-react'
import { api } from '@/api/client'
import { fieldError } from '@/api/query-client'
import { useMe } from '@/auth/me'
import { Button } from '@/components/ui/Button'
import { Card } from '@/components/ui/Card'
import { TextField } from '@/components/ui/Field'
import { PageHeader } from '@/components/ui/PageHeader'
import { toast } from '@/components/ui/toast'
import { NotificationsCard } from '@/features/notifications/NotificationsCard'
import { ProfileCard } from './ProfileCard'

export function AccountPage() {
  const me = useMe()
  return (
    <div className="flex flex-col gap-5">
      <PageHeader title="My account" description="Who you are here, and how you sign in" />
      <ProfileCard name={me.name} email={me.email} roles={me.roles} />
      <div className="grid items-start gap-5 lg:grid-cols-3">
        <div className="min-w-0 lg:col-span-2">
          <NotificationsCard />
        </div>
        <Card
          icon={LockKeyhole}
          title="Password"
          description="Changing it signs you out everywhere else."
          className="min-w-0"
        >
          <ChangePassword />
        </Card>
      </div>
    </div>
  )
}

function ChangePassword() {
  const [current, setCurrent] = useState('')
  const [password, setPassword] = useState('')
  const change = useMutation({
    mutationFn: () => api.PUT('/api/v1/me/password', { body: { current, password } }),
    onSuccess: () => {
      setCurrent('')
      setPassword('')
      toast('Password changed. Anywhere else you were signed in has been signed out.')
    },
  })
  return (
    <form
      className="flex flex-col gap-4"
      onSubmit={(e) => {
        e.preventDefault()
        change.mutate()
      }}
    >
      <TextField
        label="Current password"
        type="password"
        autoComplete="current-password"
        required
        value={current}
        error={fieldError(change.error, 'current')}
        onChange={(e) => {
          setCurrent(e.target.value)
        }}
      />
      <TextField
        label="New password"
        type="password"
        autoComplete="new-password"
        hint="At least 10 characters."
        required
        value={password}
        error={fieldError(change.error, 'password')}
        onChange={(e) => {
          setPassword(e.target.value)
        }}
      />
      <Button type="submit" className="self-start" disabled={change.isPending}>
        Change password
      </Button>
    </form>
  )
}
