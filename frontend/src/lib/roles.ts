/** The roles, and what each is for. The server's list is internal/domain/roles.go. */
export const ROLES = [
  ['admin', 'Administrator', 'Everything, including users and settings.'],
  ['user', 'User', 'Opens tickets and sees their own.'],
] as const

export const roleLabel = (role: string): string =>
  ROLES.find(([name]) => name === role)?.[1] ?? role
