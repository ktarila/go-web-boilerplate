import { useQuery } from '@tanstack/react-query'
import { Eye } from 'lucide-react'
import { Link, useParams } from 'react-router'
import { api, body } from '@/api/client'
import { Container } from '@/components/layout/Container'
import { Loaded } from '@/components/ui/Loaded'
import { useMe } from '@/auth/me'
import { NotAllowed } from '@/routes/ErrorPage'
import { canEditWebsite } from '@/components/layout/menu'
import { Titled } from './SitePage'

/** A page's draft, as it will look once published. Only its editors see it. */
export function PreviewPage() {
  const { id = '' } = useParams()
  const allowed = canEditWebsite(useMe().roles)
  const page = useQuery({
    queryKey: ['cms_pages', id],
    queryFn: () => body(api.GET('/api/v1/cms/pages/{id}', { params: { path: { id } } })),
    enabled: allowed,
  })
  if (!allowed) return <NotAllowed />
  return (
    <Loaded query={page}>
      {(p) => (
        <>
          <Container className="pb-0">
            <div
              role="status"
              className="mx-auto mb-6 flex max-w-6xl flex-wrap items-center gap-x-4 gap-y-2 rounded-card bg-warn-soft px-5 py-3 text-[14px] text-warn-text"
            >
              <Eye className="size-4.5 shrink-0" aria-hidden />
              <p className="min-w-0 flex-1">
                <strong>Preview of the draft.</strong>{' '}
                {p.state === 'draft'
                  ? 'This page is not on the website yet.'
                  : 'Visitors see the published page until you publish.'}
              </p>
              <Link
                to={`/app/website/${p.id}`}
                className="font-semibold underline underline-offset-2"
              >
                Back to editing
              </Link>
            </div>
          </Container>
          <Titled content={p.draft} />
        </>
      )}
    </Loaded>
  )
}
