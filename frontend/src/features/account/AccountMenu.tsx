import { useEffect, useRef } from 'react'
import { useMutation } from '@tanstack/react-query'
import { ChevronDown, CircleUser, LogOut, VenetianMask } from 'lucide-react'
import { Link, useLocation } from 'react-router'
import { api, body } from '@/api/client'
import { Can } from '@/auth/can'
import { useMe } from '@/auth/me'
import { startAgainAt } from '@/auth/session'
import { Avatar } from '@/components/ui/Avatar'
import { Button } from '@/components/ui/Button'

const ITEM =
  'flex w-full items-center gap-2.5 rounded-field px-3 py-2.5 text-left font-medium hover:bg-sunken lg:py-2'

/** Your name, and what you can do about being signed in. In the top bar. */
export function AccountMenu() {
  const me = useMe()
  const ref = useRef<HTMLDetailsElement>(null)
  const { pathname } = useLocation()
  useEffect(() => {
    ref.current?.removeAttribute('open')
  }, [pathname])
  useEffect(() => {
    const close = (e: Event) => {
      const menu = ref.current
      if (e instanceof KeyboardEvent ? e.key === 'Escape' : !menu?.contains(e.target as Node))
        menu?.removeAttribute('open')
    }
    document.addEventListener('pointerdown', close)
    document.addEventListener('keydown', close)
    return () => {
      document.removeEventListener('pointerdown', close)
      document.removeEventListener('keydown', close)
    }
  }, [])
  const signOut = useMutation({
    mutationFn: () => api.DELETE('/api/v1/auth/session'),
    onSuccess: () => {
      startAgainAt('/login')
    },
  })
  return (
    <details ref={ref} className="relative">
      <summary className="flex min-h-11 cursor-pointer list-none items-center gap-2.5 rounded-field p-1 transition-colors hover:bg-sunken sm:pr-2.5 [&::-webkit-details-marker]:hidden">
        <Avatar name={me.name} />
        <span className="min-w-0 leading-tight max-sm:sr-only">
          <span className="block max-w-44 truncate text-[13px] font-semibold">{me.name}</span>
          <span className="block max-w-44 truncate text-xs text-fg-3">{me.email}</span>
        </span>
        <ChevronDown className="size-4 shrink-0 text-fg-3 max-sm:hidden" aria-hidden />
      </summary>
      <div className="absolute top-full right-0 mt-2 w-60 animate-rise rounded-card border border-line-strong bg-surface p-1.5 ">
        <Link to="/app/account" className={ITEM}>
          <CircleUser className="size-4 text-fg-3" aria-hidden />
          My account
        </Link>
        <Can op="impersonate">
          <Link to="/admin/users" className={ITEM}>
            <VenetianMask className="size-4 text-fg-3" aria-hidden />
            Act as someone else
          </Link>
        </Can>
        <hr className="my-1.5 border-line" />
        <button
          type="button"
          className={ITEM}
          onClick={() => {
            signOut.mutate()
          }}
        >
          <LogOut className="size-4 text-fg-3" aria-hidden />
          Sign out
        </button>
      </div>
    </details>
  )
}

/** Says, on every page, that you are acting as someone else. */
export function ImpersonationBanner() {
  const me = useMe()
  const stop = useMutation({
    mutationFn: () => body(api.POST('/api/v1/auth/impersonation/stop')),
    onSuccess: () => {
      startAgainAt(`/admin/users/${me.id}`)
    },
  })
  if (!me.impersonator) return null
  return (
    <div
      role="status"
      className="flex flex-wrap items-center justify-center gap-x-4 gap-y-2 bg-warn-soft px-4 py-1.5 text-[13px] font-medium text-warn-text"
    >
      <span>
        {me.impersonator}, you are acting as <strong>{me.name}</strong>. The audit log names you
        both.
      </span>
      <Button
        variant="outline"
        className="sm:h-8"
        disabled={stop.isPending}
        onClick={() => {
          stop.mutate()
        }}
      >
        Stop
      </Button>
    </div>
  )
}
