import { useState, type ReactNode } from 'react'
import { useMutation } from '@tanstack/react-query'
import { api, body, type Schema } from '@/api/client'
import { startAgainAt } from '@/auth/session'
import { Button } from '@/components/ui/Button'
import { UserX, VenetianMask } from 'lucide-react'
import { Dialog, DialogButtons } from '@/components/ui/Dialog'
import { toast } from '@/components/ui/toast'

type User = Schema['User']
type Question = 'deactivate' | 'impersonate'

/** What an administrator can do to a user. Draw `dialog` somewhere: `ask` fills it. */
export const useUserActions = () => {
  const [asking, setAsking] = useState<[Question, User] | null>(null)
  const close = () => {
    setAsking(null)
  }
  const activate = useMutation({
    mutationFn: ({ user, active }: { user: User; active: boolean }) =>
      body(
        api.PUT('/api/v1/admin/users/{id}/active', {
          params: { path: { id: user.id } },
          body: { active },
        }),
      ),
    onSuccess: ({ name, active }) => {
      close()
      toast(active ? `${name} can sign in again.` : `${name} can no longer sign in.`)
    },
  })
  const sendLink = useMutation({
    mutationFn: (user: User) =>
      api.POST('/api/v1/admin/users/{id}/password-link', { params: { path: { id: user.id } } }),
    onSuccess: (_, user) => {
      toast(`A link to set a password is on its way to ${user.email}.`)
    },
  })
  let dialog: ReactNode = null
  if (asking) {
    const [question, user] = asking
    dialog =
      question === 'impersonate' ? (
        <ActAs user={user} onClose={close} />
      ) : (
        <Dialog icon={UserX} tone="red" title={`Deactivate ${user.name}?`} onClose={close}>
          <p className="text-fg-2">
            They will be signed out at once and will not be able to sign in. Nothing they have done
            is lost, and you can activate them again.
          </p>
          <DialogButtons>
            <Button variant="ghost" onClick={close}>
              Cancel
            </Button>
            <Button
              variant="danger"
              disabled={activate.isPending}
              onClick={() => {
                activate.mutate({ user, active: false })
              }}
            >
              Deactivate
            </Button>
          </DialogButtons>
        </Dialog>
      )
  }
  return {
    ask: (question: Question, user: User) => {
      setAsking([question, user])
    },
    dialog,
    activate,
    sendLink,
  }
}

function ActAs({ user, onClose }: { user: User; onClose: () => void }) {
  const start = useMutation({
    mutationFn: () =>
      body(
        api.POST('/api/v1/admin/users/{id}/impersonate', {
          params: { path: { id: user.id } },
        }),
      ),
    onSuccess: () => {
      startAgainAt('/app')
    },
  })
  return (
    <Dialog icon={VenetianMask} title={`Act as ${user.name}?`} onClose={onClose}>
      <form
        onSubmit={(e) => {
          e.preventDefault()
          start.mutate()
        }}
      >
        <p className="mb-5 text-fg-2">
          You will be able to do everything they can. The audit log will name you both.
        </p>
        <DialogButtons>
          <Button variant="ghost" onClick={onClose}>
            Cancel
          </Button>
          <Button type="submit" disabled={start.isPending || start.isSuccess}>
            Act as {user.name}
          </Button>
        </DialogButtons>
      </form>
    </Dialog>
  )
}
