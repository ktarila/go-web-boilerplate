# dev

_In Symfony: the web debug toolbar._

This folder contains the Dev toolbar, the bar at the bottom of each page during development, which shows what each request did. `main.tsx` adds it only when
Vite serves the app, as `make dev` does. It is not in what `make build` builds.

It is an app of its own, beside the real one. A `Server-Timing` header says which request an answer is for, so nothing in `api/` has to know
of it. The steps come from [`internal/tracing`](../../../internal/tracing/README.md), which also explains what is recorded.
