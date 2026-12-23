/** The first thing a keyboard reaches: a way past the menu. */
export function SkipLink() {
  return (
    <a
      href="#main"
      className="sr-only rounded-field bg-ink px-4 py-2.5 font-medium text-on-ink focus:not-sr-only focus:absolute focus:top-2 focus:left-2 focus:z-50"
    >
      Skip to the page
    </a>
  )
}
