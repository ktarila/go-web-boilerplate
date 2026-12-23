import { useEffect } from 'react'
import { useQuery } from '@tanstack/react-query'
import { Globe } from 'lucide-react'
import { Link, useParams } from 'react-router'
import { useApp } from '@/api/app'
import { api, body } from '@/api/client'
import { ApiProblem } from '@/api/problem'
import { Container } from '@/components/layout/Container'
import { buttonClass } from '@/components/ui/Button'
import { EmptyState } from '@/components/ui/EmptyState'
import { Loaded } from '@/components/ui/Loaded'
import { NotFound } from '@/routes/ErrorPage'
import { PageView, type PageContent } from './Blocks'

const ADDRESS = /^[a-z0-9]+(-[a-z0-9]+)*$/

/** A published page of the website, at / or /its-address. */
export function SitePage() {
  const slug = useParams()['*'] ?? ''
  const page = useQuery({
    queryKey: ['cms_pages', 'live', slug],
    queryFn: () => body(api.GET('/api/v1/site/page', { params: { query: { slug } } })),
    enabled: slug === '' || ADDRESS.test(slug),
    retry: (count, error) => !(error instanceof ApiProblem && error.status === 404) && count < 2,
  })
  const missing =
    (slug !== '' && !ADDRESS.test(slug)) ||
    (page.error instanceof ApiProblem && page.error.status === 404)
  if (missing) return <Container>{slug === '' ? <NoHomePage /> : <NotFound />}</Container>
  return <Loaded query={page}>{(p) => <Titled content={p} />}</Loaded>
}

/** What the front page says until one is published: make db-seed adds one. */
function NoHomePage() {
  return (
    <EmptyState
      icon={Globe}
      title="There is no home page yet"
      description="Sign in as an editor, open Website, and publish one."
      action={
        <Link to="/login" className={buttonClass()}>
          Sign in
        </Link>
      }
    />
  )
}

/** The page, named in the browser's tab and for search engines. */
export function Titled({ content }: { content: PageContent }) {
  const app = useApp().data?.name
  useEffect(() => {
    const before = document.title
    document.title = [content.title, app].filter(Boolean).join(' · ')
    const meta = document.querySelector('meta[name=description]') ?? document.createElement('meta')
    meta.setAttribute('name', 'description')
    meta.setAttribute('content', content.description)
    document.head.append(meta)
    return () => {
      document.title = before
    }
  }, [content.title, content.description, app])
  return <PageView content={content} />
}
