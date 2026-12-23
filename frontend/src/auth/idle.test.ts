import { IDLE_MS, watchIdle } from './idle'
import { timeOut } from './session'

vi.mock('./session', () => ({ timeOut: vi.fn() }))

let stop: () => void

beforeEach(() => {
  vi.useFakeTimers()
  // eslint-disable-next-line no-restricted-globals -- a time, not a credential
  localStorage.clear()
  vi.mocked(timeOut).mockClear()
  stop = watchIdle()
})

afterEach(() => {
  stop()
  vi.useRealTimers()
})

it('signs out after half an hour without input', () => {
  vi.advanceTimersByTime(IDLE_MS - 1000)
  expect(timeOut).not.toHaveBeenCalled()
  vi.advanceTimersByTime(16_000)
  expect(timeOut).toHaveBeenCalled()
})

it('starts counting again at each input', () => {
  vi.advanceTimersByTime(IDLE_MS - 60_000)
  window.dispatchEvent(new Event('keydown'))
  vi.advanceTimersByTime(IDLE_MS - 60_000)
  expect(timeOut).not.toHaveBeenCalled()
})

it('counts input in another tab', () => {
  vi.advanceTimersByTime(IDLE_MS - 60_000)
  // eslint-disable-next-line no-restricted-globals -- a time, not a credential
  localStorage.setItem('last-active', String(Date.now()))
  vi.advanceTimersByTime(IDLE_MS - 60_000)
  expect(timeOut).not.toHaveBeenCalled()
})

it('does not let input after a sleep bring the session back', () => {
  vi.setSystemTime(Date.now() + IDLE_MS * 2) // no timer ran meanwhile
  window.dispatchEvent(new Event('pointermove'))
  expect(timeOut).toHaveBeenCalled()
})
