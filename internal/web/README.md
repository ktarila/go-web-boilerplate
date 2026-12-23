# web

*In Symfony: serving `public/build` from Webpack Encore or AssetMapper.*

This package serves the React app, which is embedded in the binary. Thus, the application can be deployed as one file.

If an address does not match a file, `index.html` is returned and React Router displays the page. Files with a hash in their name
are cached for a year.

During development, Vite serves the pages at http://localhost:5190 and forwards requests for `/api` to the Go server.
