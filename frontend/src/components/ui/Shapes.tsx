import { cn } from '@/lib/cn'

const COLOURS = {
  c: 'fill-cobalt',
  m: 'fill-marigold',
  o: 'fill-coral',
  g: 'fill-mint',
  s: 'fill-sky',
  p: 'fill-panel-2',
} as const

/** Each shape fills a square of 10. */
const SHAPES = {
  square: 'M0 0h10v10H0z',
  circle: 'M5 0a5 5 0 1 1 0 10A5 5 0 0 1 5 0z',
  tl: 'M10 0v10H0A10 10 0 0 1 10 0z',
  tr: 'M0 0a10 10 0 0 1 10 10H0z',
  bl: 'M0 0h10v10A10 10 0 0 1 0 0z',
  br: 'M10 0a10 10 0 0 1-10 10V0z',
  half: 'M0 0h10v5H0z',
  slope: 'M0 10L10 0v10z',
} as const

type Tile = [shape: keyof typeof SHAPES, colour: keyof typeof COLOURS] | null

const ROWS: Tile[][] = [
  [['tl', 'm'], ['square', 'p'], ['circle', 'o'], null, ['bl', 'c']],
  [
    ['square', 'c'],
    ['br', 'g'],
    ['tl', 's'],
    ['square', 'm'],
    ['half', 'p'],
  ],
  [null, ['circle', 'm'], ['square', 'p'], ['tr', 'o'], ['slope', 'g']],
  [
    ['slope', 'o'],
    ['tl', 'p'],
    ['square', 'g'],
    ['br', 'c'],
    ['circle', 's'],
  ],
]

/** The boilerplate's only decoration: flat shapes on a grid, in the bright colours. */
export function Shapes({ className }: { className?: string }) {
  return (
    <svg viewBox="0 0 50 40" aria-hidden className={cn('block', className)}>
      {ROWS.flatMap((row, y) =>
        row.map((tile, x) =>
          tile ? (
            <path
              key={`${String(x)}-${String(y)}`}
              d={SHAPES[tile[0]]}
              transform={`translate(${String(x * 10)} ${String(y * 10)})`}
              className={COLOURS[tile[1]]}
            />
          ) : null,
        ),
      )}
    </svg>
  )
}
