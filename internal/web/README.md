# web

*In Symfony: serving `public/build` from Webpack Encore or AssetMapper.*

Serves the React app from inside the binary, so a deployment is one file.

An address that is not a file gets `index.html`, and React Router takes it from
there. Files with a hash in their name are cached for a year.

In development Vite serves the pages instead, at http://localhost:5190, and passes
`/api` on to the Go server.
