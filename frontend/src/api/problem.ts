/** A failed API call, from the server's `{title, status, fields?}` body. */
export class ApiProblem extends Error {
  override readonly name = 'ApiProblem'
  readonly status: number
  /** Messages for individual form fields, on a 422. */
  readonly fields: Record<string, string>
  /** Quote this to find the failure in the server's log. */
  readonly requestId: string | undefined
  readonly #shown = new Set<string>()

  constructor(
    title: string,
    status: number,
    fields: Record<string, string> = {},
    requestId?: string,
  ) {
    super(title)
    this.status = status
    this.fields = fields
    this.requestId = requestId
  }

  /** What is wrong with a field, for a form that shows it there. */
  field(name: string): string | undefined {
    if (name in this.fields) this.#shown.add(name)
    return this.fields[name]
  }

  /** What is wrong with the fields that no form has shown. */
  get unshown(): string[] {
    return Object.entries(this.fields).flatMap(([name, said]) =>
      this.#shown.has(name) ? [] : [said],
    )
  }
}

const isRecord = (v: unknown): v is Record<string, unknown> => typeof v === 'object' && v !== null

/** Trusts nothing about the body: it may come from a proxy, not from us. */
export const problemFrom = async (response: Response): Promise<ApiProblem> => {
  const body: unknown = await response.json().catch(() => null)
  const title =
    isRecord(body) && typeof body.title === 'string'
      ? body.title
      : 'Something went wrong. Please try again.'
  const fields =
    isRecord(body) && isRecord(body.fields)
      ? Object.fromEntries(
          Object.entries(body.fields).filter(
            (f): f is [string, string] => typeof f[1] === 'string',
          ),
        )
      : {}
  return new ApiProblem(
    title,
    response.status,
    fields,
    response.headers.get('X-Request-Id') ?? undefined,
  )
}
