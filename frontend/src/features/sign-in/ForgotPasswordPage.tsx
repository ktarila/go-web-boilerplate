import { useState } from 'react'
import { useMutation } from '@tanstack/react-query'
import { Mail } from 'lucide-react'
import { Link } from 'react-router'
import { api } from '@/api/client'
import { message } from '@/api/query-client'
import { Alert } from '@/components/ui/Alert'
import { Button } from '@/components/ui/Button'
import { TextField } from '@/components/ui/Field'
import { SignInTitle } from './SignInLayout'

export function ForgotPasswordPage() {
  const [email, setEmail] = useState('')
  const ask = useMutation({
    mutationFn: () => api.POST('/api/v1/auth/password/forgot', { body: { email } }),
    meta: { quiet: true },
  })
  return (
    <>
      <SignInTitle title="Forgot password">We will email you a link to set a new one.</SignInTitle>
      <div className="mt-6 flex flex-col gap-4">
        {ask.isSuccess ? (
          <Alert tone="success">
            If {email} has an account, a link is on its way. It works for an hour.
          </Alert>
        ) : (
          <form
            className="flex flex-col gap-4"
            onSubmit={(e) => {
              e.preventDefault()
              ask.mutate()
            }}
          >
            {ask.error && <Alert tone="error">{message(ask.error)}</Alert>}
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
            <Button type="submit" disabled={ask.isPending}>
              Email me a link
            </Button>
          </form>
        )}
        <Link to="/login" className="text-sm font-semibold text-accent-text hover:underline">
          Back to sign in
        </Link>
      </div>
    </>
  )
}
