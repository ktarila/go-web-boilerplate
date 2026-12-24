import { useState } from 'react'
import { useMutation } from '@tanstack/react-query'
import { useNavigate } from 'react-router'
import { api, body } from '@/api/client'
import { fieldError } from '@/api/query-client'
import { Button } from '@/components/ui/Button'
import { Card } from '@/components/ui/Card'
import { TextField } from '@/components/ui/Field'
import { PageHeader } from '@/components/ui/PageHeader'
import { toast } from '@/components/ui/toast'
import { RoleChoice } from './RoleChoice'

/** Invites someone: they are emailed a link to choose a password. */
export function AddUserPage() {
  const navigate = useNavigate()
  const [name, setName] = useState('')
  const [email, setEmail] = useState('')
  const [roles, setRoles] = useState<string[]>(['member'])
  const add = useMutation({
    mutationFn: () => body(api.POST('/api/v1/admin/users', { body: { name, email, roles } })),
    onSuccess: (user) => {
      toast(`${user.name} has an account. An email is on its way to ${user.email}.`)
      void navigate(`/admin/users/${user.id}`)
    },
  })
  return (
    <div className="flex flex-col gap-4">
      <PageHeader
        title="Add a user"
        under={{ to: '/admin/users', label: 'Users' }}
        description="They are emailed a link to choose their password."
      />
      <Card className="max-w-3xl">
        <form
          noValidate
          className="flex flex-col gap-5"
          onSubmit={(e) => {
            e.preventDefault()
            add.mutate()
          }}
        >
          <div className="grid gap-4 sm:grid-cols-2">
            <TextField
              label="Name"
              autoComplete="off"
              value={name}
              error={fieldError(add.error, 'name')}
              onChange={(e) => {
                setName(e.target.value)
              }}
            />
            <TextField
              label="Email"
              type="email"
              autoComplete="off"
              value={email}
              error={fieldError(add.error, 'email')}
              onChange={(e) => {
                setEmail(e.target.value)
              }}
            />
          </div>
          <div>
            <p className="mb-2 text-[13px] font-semibold text-fg-2">What they may do</p>
            <RoleChoice roles={roles} onChange={setRoles} error={fieldError(add.error, 'roles')} />
          </div>
          <Button type="submit" className="self-start" disabled={add.isPending}>
            Add the user
          </Button>
        </form>
      </Card>
    </div>
  )
}
