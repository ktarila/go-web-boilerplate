import { changesIn, overview } from './changes'

it('puts changes in words', () => {
  expect(
    changesIn({
      roles: [[], ['admin', 'approver']],
      active: [true, false],
      designation: ['Manager', ''],
      name: [null, 'Aisha'],
      photos: [
        [],
        [
          { id: '1', name: 'a.png' },
          { id: '2', name: 'b.png' },
        ],
      ],
      password_hash: ['(hidden)', '(hidden)'],
      with: 'a password',
      reason: '',
    }),
  ).toEqual([
    { name: 'roles', before: 'nothing', after: 'admin, approver' },
    { name: 'active', before: 'yes', after: 'no' },
    { name: 'designation', before: 'Manager', after: 'nothing' },
    { name: 'name', before: null, after: 'Aisha' },
    { name: 'photos', before: 'nothing', after: 'a.png, b.png' },
    { name: 'password hash', before: 'hidden', after: 'changed' },
    { name: 'with', before: null, after: 'a password' },
  ])
})

it('sums an entry up', () => {
  const of = (changes: unknown) => overview(changesIn(changes))
  expect(of({})).toBe('')
  expect(of({ with: 'a password' })).toBe('with: a password')
  expect(of({ active: [true, false] })).toBe('active')
  expect(of({ a: [1, 2], b: [1, 2], c: [1, 2], d: [1, 2] })).toBe('a, b, c and 1 more')
  // Someone new: their password is hidden, so it looks like a change.
  expect(of({ name: [null, 'Aisha'], password_hash: ['(hidden)', '(hidden)'] })).toBe('')
})
