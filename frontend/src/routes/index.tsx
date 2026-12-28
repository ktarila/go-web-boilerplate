import type { ComponentType } from 'react'
import type { RouteObject } from 'react-router'
import { Navigate } from 'react-router'
import { Shell } from '@/components/layout/Shell'
import { buttonClass } from '@/components/ui/Button'
import { SiteAnchor } from '@/features/site/Blocks'
import { SIGN_IN } from '@/features/site/site'
import { SitePage } from '@/features/site/SitePage'
import { ErrorPage, NotFound } from './ErrorPage'

/** A page whose code is downloaded when it is first visited. */
const page = (load: () => Promise<ComponentType>): Pick<RouteObject, 'lazy'> => ({
  lazy: async () => ({ Component: await load() }),
})

const signIn = <SiteAnchor link={SIGN_IN} className={buttonClass()} />

/** Each area loads only when visited, so the public pages stay light. */
export const routes: RouteObject[] = [
  {
    ErrorBoundary: ErrorPage,
    // Shown while the first area's code downloads.
    HydrateFallback: () => null,
    children: [
      {
        element: <Shell home="/" account={signIn} />,
        children: [
          // The website's own pages. Any other address is not found.
          { index: true, Component: SitePage },
          { path: '*', Component: SitePage },
        ],
      },
      {
        ...page(async () => (await import('@/features/sign-in/SignInLayout')).SignInLayout),
        children: [
          {
            path: 'login',
            ...page(async () => (await import('@/features/sign-in/SignInPage')).SignInPage),
          },
          {
            path: 'forgot-password',
            ...page(
              async () =>
                (await import('@/features/sign-in/ForgotPasswordPage')).ForgotPasswordPage,
            ),
          },
          {
            path: 'set-password',
            ...page(
              async () => (await import('@/features/sign-in/SetPasswordPage')).SetPasswordPage,
            ),
          },
        ],
      },
      {
        ...page(async () => (await import('@/auth/SignedIn')).SignedIn),
        children: [
          {
            element: <Shell home="/" />,
            children: [
              {
                path: 'preview/:id',
                ...page(async () => (await import('@/features/site/PreviewPage')).PreviewPage),
              },
            ],
          },
          {
            ...page(async () => (await import('@/components/layout/Workspace')).Workspace),
            children: [
              {
                path: 'app',
                children: [
                  {
                    index: true,
                    ...page(async () => (await import('@/features/app/TodayPage')).TodayPage),
                  },
                  {
                    path: 'account',
                    ...page(
                      async () => (await import('@/features/account/AccountPage')).AccountPage,
                    ),
                  },
                  {
                    path: 'tickets',
                    ...page(
                      async () => (await import('@/features/tickets/TicketsPage')).TicketsPage,
                    ),
                  },
                  {
                    path: 'tickets/:id',
                    ...page(async () => (await import('@/features/tickets/TicketPage')).TicketPage),
                  },
                  {
                    path: 'website',
                    ...page(
                      async () => (await import('@/features/website/WebsitePage')).WebsitePage,
                    ),
                  },
                  {
                    path: 'website/:id',
                    ...page(async () => (await import('@/features/website/PageEditor')).PageEditor),
                  },
                  // make feature adds a page above this line.
                  {
                    path: 'design',
                    ...page(async () => (await import('@/features/app/DesignPage')).DesignPage),
                  },
                  { path: '*', Component: NotFound },
                ],
              },
              {
                path: 'admin',
                ...page(async () => (await import('@/features/admin/AdminShell')).AdminShell),
                children: [
                  { index: true, element: <Navigate to="users" replace /> },
                  {
                    path: 'users',
                    ...page(async () => (await import('@/features/admin/UsersPage')).UsersPage),
                  },
                  {
                    path: 'users/add',
                    ...page(async () => (await import('@/features/admin/AddUserPage')).AddUserPage),
                  },
                  {
                    path: 'users/:id',
                    ...page(async () => (await import('@/features/admin/UserPage')).UserPage),
                  },
                  {
                    path: 'settings',
                    ...page(
                      async () => (await import('@/features/admin/SettingsPage')).SettingsPage,
                    ),
                  },
                  {
                    path: 'jobs',
                    ...page(async () => (await import('@/features/admin/JobsPage')).JobsPage),
                  },
                  {
                    path: 'emails',
                    ...page(async () => (await import('@/features/admin/EmailsPage')).EmailsPage),
                  },
                  {
                    path: 'audit',
                    ...page(async () => (await import('@/features/admin/AuditPage')).AuditPage),
                  },
                  {
                    path: 'impersonations',
                    ...page(
                      async () =>
                        (await import('@/features/admin/ImpersonationsPage')).ImpersonationsPage,
                    ),
                  },
                  {
                    path: 'connections',
                    ...page(
                      async () =>
                        (await import('@/features/admin/ConnectionsPage')).ConnectionsPage,
                    ),
                  },
                  { path: '*', Component: NotFound },
                ],
              },
            ],
          },
        ],
      },
    ],
  },
]
