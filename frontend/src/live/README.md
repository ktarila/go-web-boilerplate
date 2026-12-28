# live

This folder contains the code that updates open pages when data changes.

`useLive` listens to `GET /api/v1/events`. The server sends the name of the table that has changed, and queries whose key starts with that
name are requested again. A page is therefore updated automatically if its query keys follow this convention:

```ts
queryKey: ['cms_pages', id]
```

A page that also shows rows of a second table needs a line in `collect`, in `live.ts`. For example, a change to `jobs` requests
`exports` again, because the progress of a spreadsheet is in its job.

`sse.ts` reads the stream. The browser's `EventSource` is not used because it cannot send an `Authorization` header.

The server side is in [`internal/live`](../../../internal/live).
