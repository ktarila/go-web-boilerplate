# api

This folder contains the API client. `schema.d.ts` and `limits.ts` are generated from the Go routes by `make openapi` and
should not be edited. `MOST` in `limits.ts` holds the number of items that a list may have, from its `count` tag in Go.

```ts
const tickets = useQuery({
  queryKey: ['tickets', filters],
  queryFn: () => body(api.GET('/api/v1/tickets', { params: { query: filters } })),
})
```

The address, the parameters, and the response are typed. A failed request throws an `ApiProblem`, and
`fieldError(mutation.error, 'title')` returns the message for one field, which the form has to display. The messages for
fields that no form asked for are shown in a notification, so a refusal is never silent.

**The first part of a query key should be the name of the table that it shows.** This is how [`live`](../live) determines which data to
request again.
