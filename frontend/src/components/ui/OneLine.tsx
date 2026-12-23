/** Text kept to one line of a table, cut short with … if it is too long. */
export function OneLine({ children }: { children: string }) {
  if (!children) return null
  return (
    <span title={children} className="block truncate @4xl:max-w-32 @6xl:max-w-64">
      {children}
    </span>
  )
}
