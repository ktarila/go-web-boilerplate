// Applies the saved theme before first paint. A file, because the content
// policy allows no inline scripts. src/lib/theme.ts owns the key.
try {
  const saved = localStorage.getItem('theme')
  const dark = saved ? saved === 'dark' : matchMedia('(prefers-color-scheme: dark)').matches
  document.documentElement.classList.toggle('dark', dark)
} catch {
  // Storage is blocked: stay light.
}
