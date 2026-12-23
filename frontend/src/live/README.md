# live

Keeps what is on screen up to date.

`useLive` listens to `GET /api/v1/events`. The server says only which table has
changed, and every query whose key starts with that table is fetched again. So a
page gets this for nothing, if its keys are named that way:

```ts
queryKey: ['tickets', id]
```

`sse.ts` reads the stream. The browser's own `EventSource` cannot send an
`Authorization` header, so it is not used.

The server's half is [`internal/live`](../../../internal/live).
