// Writes src/api/limits.ts: how many a list in the API may hold, from openapi.json,
// where Go's count tags put it. Run by `make openapi`, after the types, which
// cannot say it.
import { readFileSync, writeFileSync } from 'node:fs'

const limits = () => {
  const { components } = JSON.parse(
    readFileSync(new URL('../api/openapi.json', import.meta.url), 'utf8'),
  )
  const most = Object.entries(components.schemas).flatMap(([name, { properties = {} }]) => {
    const lists = Object.entries(properties).filter(([, p]) => p.maxItems !== undefined)
    if (lists.length === 0) return []
    return `  ${name}: { ${lists.map(([field, p]) => `${field}: ${p.maxItems}`).join(', ')} },\n`
  })
  return `// Generated from api/openapi.json by \`make openapi\`. Do not edit.

/** The most a list may hold, by its type and field. */
export const MOST = {${most.length ? '\n' : ''}${most.join('')}} as const
`
}

writeFileSync(new URL('./src/api/limits.ts', import.meta.url), limits())
