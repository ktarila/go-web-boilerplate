import { useEffect, useState } from 'react'
import { Compass } from 'lucide-react'
import { isRouteErrorResponse, Link, useRouteError } from 'react-router'
import { ApiProblem } from '@/api/problem'
import { Tile } from '@/components/ui/Tile'
import { buttonClass } from '@/components/ui/Button'
import { Loading } from '@/components/ui/Loading'

/** Nothing at this address. */
export function NotFound() {
  return <Message title="Page not found" detail="The link may be old or mistyped." />
}

/** A page this person may not see. */
export function NotAllowed() {
  return <Message title="Not allowed" detail="Your account does not have access to this page." />
}

/** How each browser says it could not load a page's file. */
const FILE_GONE =
  /dynamically imported module|Importing a module script failed|Unable to preload CSS/

/**
 * Whether to load the whole page afresh. A deploy replaces the files pages are
 * loaded from, so a tab left open asks for ones that have gone. Not twice in a
 * minute: a file that is really missing is said to be.
 */
const stale = (error: unknown): boolean => {
  if (!(error instanceof Error) || !FILE_GONE.test(error.message)) return false
  // eslint-disable-next-line no-restricted-globals -- a time, not a credential
  return Date.now() - Number(sessionStorage.getItem(RELOADED)) >= 60_000
}

const RELOADED = 'reloaded-for-files'

/** A page failed to load or draw. */
export function ErrorPage() {
  const error = useRouteError()
  const [reload] = useState(() => stale(error))
  useEffect(() => {
    if (!reload) return
    // eslint-disable-next-line no-restricted-globals
    sessionStorage.setItem(RELOADED, String(Date.now()))
    window.location.reload()
  }, [reload])
  if (reload) return <Loading />
  if (isRouteErrorResponse(error) && error.status === 404) return <NotFound />
  console.error(error)
  const reference = error instanceof ApiProblem ? error.requestId : undefined
  return (
    <Message
      title="Something went wrong"
      detail={
        'Please reload the page.' + (reference ? ` If it keeps happening, quote ${reference}.` : '')
      }
    />
  )
}

function Message({ title, detail }: { title: string; detail: string }) {
  return (
    <div className="mx-auto max-w-xl px-4 py-24 text-center">
      <Tile icon={Compass} size="lg" className="mx-auto mb-4" />
      <h1 className="text-2xl font-semibold">{title}</h1>
      <p className="mt-2 text-fg-2">{detail}</p>
      <Link to="/" className={buttonClass('primary', 'mt-6')}>
        Go to the front page
      </Link>
    </div>
  )
}
