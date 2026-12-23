import { Outlet } from 'react-router'
import { useMe } from '@/auth/me'
import { NotAllowed } from '@/routes/ErrorPage'

/** The admin area. The server refuses anyone else too; this only says so kindly. */
export function AdminShell() {
  return useMe().roles.includes('admin') ? <Outlet /> : <NotAllowed />
}
