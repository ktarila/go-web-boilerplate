import { useEffect, useState } from 'react'
import { useMutation } from '@tanstack/react-query'
import { LockKeyhole } from 'lucide-react'
import { Link } from 'react-router'
import { api } from '@/api/client'
import { fieldError, message } from '@/api/query-client'
import { Alert } from '@/components/ui/Alert'
import { Button, buttonClass } from '@/components/ui/Button'
import { TextField } from '@/components/ui/Field'
import { SignInTitle } from './SignInLayout'

/** Where an emailed link leads. Its secret comes after the #. */
export function SetPasswordPage() {
  const [link] = useState(() => window.location.hash.slice(1))
  const [password, setPassword] = useState('')
  useEffect(() => {
    // Not left in the address bar, or in the browser's history.
    window.history.replaceState(window.history.state, '', window.location.pathname)
  }, [])
  const save = useMutation({
    mutationFn: () => api.POST('/api/v1/auth/password', { body: { link, password } }),
    meta: { quiet: true },
  })
  const wrong = fieldError(save.error, 'password')
  return (
    <>
      <SignInTitle title="Set password" />
      <div className="mt-6 flex flex-col gap-4">
        {save.isSuccess ? (
          <>
            <Alert tone="success">Your password is set.</Alert>
            <Link to="/login" className={buttonClass()}>
              Sign in
            </Link>
          </>
        ) : !link ? (
          <>
            <Alert tone="error">This link is not complete. Open it from the email again.</Alert>
            <Link
              to="/forgot-password"
              className="text-sm font-semibold text-accent-text hover:underline"
            >
              Ask for a new link
            </Link>
          </>
        ) : (
          <form
            className="flex flex-col gap-4"
            onSubmit={(e) => {
              e.preventDefault()
              save.mutate()
            }}
          >
            {save.error && !wrong && <Alert tone="error">{message(save.error)}</Alert>}
            <TextField
              label="New password"
              icon={LockKeyhole}
              type="password"
              autoComplete="new-password"
              hint="At least 10 characters."
              error={wrong}
              required
              value={password}
              onChange={(e) => {
                setPassword(e.target.value)
              }}
            />
            <Button type="submit" disabled={save.isPending}>
              Set password
            </Button>
          </form>
        )}
      </div>
    </>
  )
}
