import { useState } from 'react'
import { useMutation } from '@tanstack/react-query'
import { LockKeyhole, Mail } from 'lucide-react'
import { Link, Navigate, useSearchParams } from 'react-router'
import { api, body } from '@/api/client'
import { message } from '@/api/query-client'
import { useSession } from '@/auth/me'
import { safePath, startAgainAt } from '@/auth/session'
import { Alert } from '@/components/ui/Alert'
import { Button } from '@/components/ui/Button'
import { TextField } from '@/components/ui/Field'
import { SignInTitle } from './SignInLayout'

export function SignInPage() {
  const [params] = useSearchParams()
  const session = useSession()
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const to = safePath(params.get('to'))

  const signIn = useMutation({
    mutationFn: () => body(api.POST('/api/v1/auth/session', { body: { email, password } })),
    onSuccess: () => {
      startAgainAt(to)
    },
    meta: { quiet: true },
  })
  if (session.data && !signIn.isSuccess) return <Navigate to={to} replace />

  return (
    <>
      <SignInTitle title="Sign in" />
      <form
        className="mt-6 flex flex-col gap-4"
        onSubmit={(e) => {
          e.preventDefault()
          signIn.mutate()
        }}
      >
        {signIn.error ? (
          <Alert tone="error">{message(signIn.error)}</Alert>
        ) : (
          params.has('expired') && (
            <Alert tone="notice">Your session timed out. Sign in again to carry on.</Alert>
          )
        )}
        <TextField
          label="Email"
          icon={Mail}
          type="email"
          autoComplete="username"
          required
          value={email}
          onChange={(e) => {
            setEmail(e.target.value)
          }}
        />
        <TextField
          label="Password"
          icon={LockKeyhole}
          type="password"
          autoComplete="current-password"
          required
          value={password}
          onChange={(e) => {
            setPassword(e.target.value)
          }}
        />
        <Link
          to="/forgot-password"
          className="text-xs font-semibold text-accent-text hover:underline"
        >
          Forgot password?
        </Link>
        <Button
          type="submit"
          className="w-full sm:h-11"
          disabled={signIn.isPending || signIn.isSuccess}
        >
          Sign in
        </Button>
      </form>
    </>
  )
}
