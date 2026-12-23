# api

The API client. `schema.d.ts` is generated from the Go routes by `make openapi`;
do not edit it.

```ts
const tickets = useQuery({
  queryKey: ['tickets', filters],
  queryFn: () => body(api.GET('/api/v1/tickets', { params: { query: filters } })),
})
```

The address, the parameters and the answer are all typed. A call that fails throws
an `ApiProblem`, and `fieldError(mutation.error, 'title')` is the message for one
field.

**Start a query's key with the table it shows.** That is how [`live`](../live)
knows what to fetch again.
