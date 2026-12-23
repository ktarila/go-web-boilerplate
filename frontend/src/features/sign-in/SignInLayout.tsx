import type { ReactNode } from 'react'
import { Outlet } from 'react-router'
import { useApp } from '@/api/app'
import { Brand } from '@/components/layout/Brand'
import { Shapes } from '@/components/ui/Shapes'

/** The page signing in happens on: the form, beside a panel of flat shapes. */
export function SignInLayout() {
  return (
    <div className="flex min-h-screen bg-surface">
      <main className="flex min-w-0 flex-1 flex-col px-5 py-6 sm:px-10">
        <div>
          <Brand to="/" />
        </div>
        <div className="flex flex-1 flex-col justify-center py-12">
          <section className="mx-auto w-full max-w-sm">
            <Outlet />
          </section>
        </div>
        <Help />
      </main>
      <aside className="hidden w-1/2 bg-panel lg:block" aria-hidden>
        <Shapes className="sticky top-0 h-screen w-full p-12 xl:p-20" />
      </aside>
    </div>
  )
}

function Help() {
  const { data } = useApp()
  if (!data?.contactEmail && !data?.contactPhone) return null
  return (
    <p className="text-[13px] text-fg-2">
      Need help?{' '}
      {data.contactEmail && (
        <a
          href={`mailto:${data.contactEmail}`}
          className="font-semibold text-accent-text underline underline-offset-2"
        >
          {data.contactEmail}
        </a>
      )}{' '}
      {data.contactPhone}
    </p>
  )
}

export function SignInTitle({ title, children }: { title: string; children?: ReactNode }) {
  return (
    <>
      <h1 className="text-3xl font-semibold">{title}</h1>
      {children && <p className="mt-1 text-fg-2">{children}</p>}
    </>
  )
}
