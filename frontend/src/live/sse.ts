/** One server-sent event. */
export interface LiveEvent {
  topic: string
  id: string
}

/**
 * Reads server-sent events. The browser's own EventSource cannot send the
 * access token, so this reads the stream by hand.
 */
export async function* readEvents(
  body: ReadableStream<Uint8Array>,
): AsyncGenerator<LiveEvent, void> {
  const reader = body.getReader()
  const decoder = new TextDecoder()
  let text = ''
  for (;;) {
    const { done, value } = await reader.read()
    if (done) return
    text += decoder.decode(value, { stream: true })
    const blocks = text.split('\n\n')
    text = blocks.pop() ?? ''
    for (const block of blocks) {
      const field = (name: string): string | undefined =>
        block
          .split('\n')
          .find((line) => line.startsWith(`${name}: `))
          ?.slice(name.length + 2)
      const topic = field('event')
      if (topic) yield { topic, id: field('data') ?? '' }
    }
  }
}
