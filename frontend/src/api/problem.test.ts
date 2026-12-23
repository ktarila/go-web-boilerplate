import { problemFrom } from './problem'

const respond = (body: string, status: number) =>
  problemFrom(new Response(body, { status, headers: { 'X-Request-Id': 'abc-123' } }))

it("shows the server's own words and field messages", async () => {
  const problem = await respond('{"title":"Too late.","status":422,"fields":{"date":"Past"}}', 422)
  expect(problem).toMatchObject({
    message: 'Too late.',
    status: 422,
    fields: { date: 'Past' },
    requestId: 'abc-123',
  })
})

it('never shows a body that is not ours', async () => {
  const problem = await respond('<html>502 Bad Gateway nginx</html>', 502)
  expect(problem).toMatchObject({ status: 502, fields: {} })
  expect(problem.message).toBe('Something went wrong. Please try again.')
})
