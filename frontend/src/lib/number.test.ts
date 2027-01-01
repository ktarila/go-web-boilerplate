import { expect, it } from 'vitest'
import { count } from './number'

it('writes a number the same way on every computer', () => {
  expect(count(0)).toBe('0')
  expect(count(1_234_567)).toBe('1,234,567')
})
