import { Outlet, useLocation } from 'react-router'
import { useMe } from '@/auth/me'
import { neededAt } from '@/components/layout/menu'
import { NotAllowed } from '@/routes/ErrorPage'

/**
 * The admin area: each page for whoever may call what the menu says it needs.
 * The server refuses anyone else too; this only says so kindly.
 */
export function AdminShell() {
  const { can } = useMe()
  const needs = neededAt(useLocation().pathname)
  // An address the menu does not have leads on to one it does, or is not found.
  return !needs || can.includes(needs) ? <Outlet /> : <NotAllowed />
}
