import { expect, test } from 'vitest'
import { forExport, given, yesNo } from './filters'

test('only what is set narrows a list, and a no is set', () => {
  expect(
    given({ search: '', role: 'agent', active: yesNo('no'), mine: yesNo(''), page: 2, size: 0 }),
  ).toEqual({ role: 'agent', active: false, page: 2 })
})

test('a spreadsheet is asked for as its page was, less the paging', () => {
  expect(
    forExport(given({ search: 'ink', mine: yesNo('yes'), page: 2, size: 50, sort: '-title' })),
  ).toEqual({ search: 'ink', mine: 'true', sort: '-title' })
})
