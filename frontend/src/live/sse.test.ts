import { readEvents, type LiveEvent } from './sse'

it('reads events however the network cuts them up', async () => {
  const text =
    ': hello\n\nevent: users\ndata: 1₦\n\n: still here\n\nevent: reset\ndata: \n\nevent: cut'
  const bytes = new TextEncoder().encode(text)
  for (const size of [1, 2, 7, 1000]) {
    const stream = new ReadableStream<Uint8Array>({
      start(controller) {
        for (let i = 0; i < bytes.length; i += size) controller.enqueue(bytes.slice(i, i + size))
        controller.close()
      },
    })
    const got: LiveEvent[] = []
    for await (const event of readEvents(stream)) got.push(event)
    expect(got).toEqual([
      { topic: 'users', id: '1₦' },
      { topic: 'reset', id: '' },
    ])
  }
})
