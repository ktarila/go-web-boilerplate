import { Suspense, type ReactNode } from 'react'
import { Outlet } from 'react-router'
import { useApp } from '@/api/app'
import { SiteAnchor } from '@/features/site/Blocks'
import { useSite } from '@/features/site/site'
import { Loading } from '@/components/ui/Loading'
import { Brand } from './Brand'
import { CONTAINER } from './Container'
import { SkipLink } from './SkipLink'
import { ThemeToggle } from './ThemeToggle'

/** What every public page shares: a header, the page, and a footer. */
export function Shell({ home, account }: { home: string; account?: ReactNode }) {
  return (
    <div className="flex min-h-screen flex-col">
      <SkipLink />
      <header className="bg-surface">
        <div className={`${CONTAINER} flex h-16 items-center justify-between gap-3`}>
          <Brand to={home} compact />
          <HeaderLinks />
          <div className="flex items-center gap-2">
            <ThemeToggle />
            {account}
          </div>
        </div>
      </header>
      {/* Pages set their own width, so that a hero can run from edge to edge. */}
      <main id="main" tabIndex={-1} className="flex-1 outline-none">
        <Suspense fallback={<Loading />}>
          <Outlet />
        </Suspense>
      </main>
      <Footer />
    </div>
  )
}

/** The website's own links, where there is room for them. */
function HeaderLinks() {
  const links = useSite().data?.header ?? []
  if (links.length === 0) return null
  return (
    <nav aria-label="Website" className="mr-auto ml-6 max-md:hidden">
      <ul className="flex gap-1">
        {links.map((l) => (
          <li key={l.href + l.label}>
            <SiteAnchor
              href={l.href}
              className="flex h-10 items-center rounded-field px-3.5 text-[15px] font-medium text-fg-2 hover:bg-sunken hover:text-fg"
            >
              {l.label}
            </SiteAnchor>
          </li>
        ))}
      </ul>
    </nav>
  )
}

function Footer() {
  const { data } = useApp()
  const site = useSite().data
  const contact = [
    ...(data?.contactEmail
      ? [{ label: data.contactEmail, href: `mailto:${data.contactEmail}` }]
      : []),
    ...(data?.contactPhone
      ? [{ label: data.contactPhone, href: `tel:${data.contactPhone.replace(/[^+\d]/g, '')}` }]
      : []),
  ]
  return (
    <footer className="bg-panel text-on-panel">
      <div className={`${CONTAINER} grid gap-10 py-12 md:grid-cols-[1.4fr_1fr_1fr]`}>
        <div className="flex max-w-sm flex-col gap-3">
          <Brand to="/" />
          {site?.note && <p className="text-[13px] leading-6 text-panel-muted">{site.note}</p>}
        </div>
        <FooterColumn title="Pages" links={[...(site?.header ?? []), ...(site?.footer ?? [])]} />
        <FooterColumn title="Contact" links={contact} />
      </div>
      {data && (
        <div className={`${CONTAINER} pb-6 text-xs text-panel-muted`}>Version {data.version}</div>
      )}
    </footer>
  )
}

/** A column of links, under a small heading. */
function FooterColumn({
  title,
  links,
}: {
  title: string
  links: { label: string; href: string }[]
}) {
  if (links.length === 0) return null
  return (
    <nav aria-label={title}>
      <h2 className="font-semibold">{title}</h2>
      <ul className="mt-2 flex flex-col text-[13px]">
        {links.map((l) => (
          <li key={l.href + l.label}>
            <SiteAnchor
              href={l.href}
              className="inline-flex min-h-11 items-center text-panel-muted hover:text-on-panel hover:underline sm:min-h-8"
            >
              {l.label}
            </SiteAnchor>
          </li>
        ))}
      </ul>
    </nav>
  )
}
