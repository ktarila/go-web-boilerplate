/** The shape of a page, while it is fetched. */
export function Loading() {
  return (
    <div role="status" className="flex flex-col gap-4 p-5">
      <span className="sr-only">Loading…</span>
      {['w-1/3', 'w-full', 'w-5/6', 'w-2/3'].map((width) => (
        <span key={width} className={`h-5 rounded-field bg-sunken ${width}`} />
      ))}
    </div>
  )
}
