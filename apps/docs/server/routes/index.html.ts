// SPDX-License-Identifier: Apache-2.0

// Relative links keep the deployment path when the site runs below the host root.
export default defineEventHandler((event) => {
  setHeader(event, 'Content-Type', 'text/html; charset=utf-8')
  return `<!doctype html>
<html lang="en">
  <head>
    <meta charset="utf-8" />
    <meta name="viewport" content="width=device-width, initial-scale=1" />
    <meta http-equiv="refresh" content="0; url=en-US/getting-started/what-is-my-wishes/" />
    <meta name="robots" content="noindex, follow" />
    <title>My Wishes documentation</title>
  </head>
  <body>
    <p><a href="en-US/getting-started/what-is-my-wishes/">Documentation in English</a></p>
    <p><a lang="de" href="de-DE/getting-started/what-is-my-wishes/">Dokumentation auf Deutsch</a></p>
  </body>
</html>
`
})
