import {
  called,
  grouped,
  ms,
  plural,
  queriesOf,
  total,
  tree,
  type Body,
  type Exchange,
  type Step,
  type Trace,
} from './traces'

const place = (s: { file?: string; line?: number }): string =>
  s.file ? ` (${s.file}${s.line ? `:${String(s.line)}` : ''})` : ''

const stepText = (s: Step & { depth: number }): string => {
  const voted = s.kind === 'voter' ? ` ${s.granted ? 'granted' : 'refused'} ${s.asked ?? ''}` : ''
  const error = s.error ? ` ERROR: ${s.error}` : ''
  const answer = s.service ? ` ${called(s)}` : ''
  return `${'  '.repeat(s.depth)}${s.kind} ${s.name}${voted}${answer} ${ms(s.ms)}${error}${place(s)}`
}

const bodyText = (title: string, b: Body): string[] =>
  b.size === 0 ? [] : [`${title}, ${String(b.size)} bytes of ${b.type}:`, b.text || '(not shown)']

/** All that a request did, as text to give to Claude or to put in a bug report. */
export const asText = (t: Trace & { address?: string }, exchange?: Exchange): string => {
  const part = (title: string, lines: string[]): string[] =>
    lines.length > 0 ? ['', `## ${title}`, ...lines] : []
  const queries = queriesOf(t)
  const votes = t.steps.filter((s) => s.kind === 'voter')
  const outcome = t.status ? String(t.status) : t.failed ? 'failed' : 'done'
  return [
    `# ${t.name}`,
    `${t.address ?? t.kind}: ${outcome} in ${ms(t.ms)}, ${ms(total(queries))} of it in queries`,
    ...part(
      'Request',
      exchange
        ? [...bodyText('Sent', exchange.sent), ...bodyText('Answered', exchange.answered)]
        : [],
    ),
    ...part('Steps', tree(t.steps).map(stepText)),
    ...part(
      'Queries',
      grouped(queries).flatMap(({ first, times, ms: took }) => [
        `${first.name}: ${plural(times, 'time', 'times')}, ${ms(took)}, ${plural(first.rows, 'row', 'rows')}${place(first)}`,
        first.sql ?? '',
        ...(first.values ?? []).map((v, i) => `$${String(i + 1)} = ${v}`),
        '',
      ]),
    ),
    ...part('Security', [
      ...(t.gate
        ? [
            `route: ${t.gate.allowed ? 'granted' : 'refused'}, needs ${t.gate.needs}; has ${(t.gate.holds ?? []).join(', ') || 'no role'}`,
          ]
        : []),
      ...votes.map(
        (s) =>
          `${s.asked ?? ''} on ${s.record ?? ''}: ${s.granted ? 'granted' : 'refused'}. ${s.reason ?? ''}`,
      ),
      ...t.offers.map(
        (o) =>
          `button ${o.action} on ${o.record}: ${String(o.yes)} yes, ${String(o.no)} no. ${Object.keys(o.reasons).join(' ')}`,
      ),
    ]),
    ...part(
      'Changes',
      t.changes.map((c) => `${c.action} ${c.table} ${c.id} ${JSON.stringify(c.changes)}`),
    ),
    ...part(
      'Started',
      t.started.map((s) => `${s.kind} ${s.id}`),
    ),
    ...part(
      'Log',
      t.logs.map((l) => {
        const fields = (l.fields ?? []).map((f) => `${f.name}=${f.value}`).join(' ')
        return `${l.level} ${l.message} ${fields}${place(l)}`
      }),
    ),
  ].join('\n')
}
