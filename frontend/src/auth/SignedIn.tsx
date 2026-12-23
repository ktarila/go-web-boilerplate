import { Navigate, Outlet, useLocation } from 'react-router'
import { Loading } from '@/components/ui/Loading'
import { useLive } from '@/live/live'
import { useIdle } from './idle'
import { MeContext, useSession } from './me'
import { timedOutAt, wasSignedIn } from './session'

/** Everything inside is only for people who are signed in. */
export function SignedIn() {
  const session = useSession()
  const { pathname, search } = useLocation()
  if (session.isPending) return <Loading />
  if (session.error && !session.data) throw session.error
  if (!session.data) {
    const from = pathname + search
    const to = wasSignedIn() ? timedOutAt(from) : `/login?to=${encodeURIComponent(from)}`
    return <Navigate to={to} replace />
  }
  return (
    <MeContext value={session.data}>
      <Live />
      <Outlet />
    </MeContext>
  )
}

function Live() {
  useLive()
  useIdle()
  return null
}
