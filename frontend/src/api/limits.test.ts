import doc from '../../../api/openapi.json'
import { MOST } from './limits'

it('is what the API says; if not, run make openapi', () => {
  const said: Record<string, Record<string, number>> = {}
  for (const [name, schema] of Object.entries(doc.components.schemas)) {
    for (const [field, p] of Object.entries(schema.properties)) {
      if ('maxItems' in p) (said[name] ??= {})[field] = p.maxItems as number
    }
  }
  expect(MOST).toEqual(said)
})
