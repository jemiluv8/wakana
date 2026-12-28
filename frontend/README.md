# TanStack Start - Basic React Query Example

A TanStack Start example demonstrating integration with TanStack Query (React Query).

- [TanStack Router Docs](https://tanstack.com/router)
- [TanStack Query Docs](https://tanstack.com/query)

## Start a new project based on this example

To start a new project based on this example, run:

```sh
npx gitpick TanStack/router/tree/main/examples/react/start-basic-react-query start-basic-react-query
```

## Getting Started

From your terminal:

```sh
pnpm install
pnpm dev
```

This starts your app in development mode, rebuilding assets on file changes.

## Build

To build the app for production:

```sh
pnpm build
```

## OTP login end-to-end test

Run the frontend against a local Wakana API configured to send SMTP mail to
MailHog. The API must be available to the frontend at the URL in
`VITE_PUBLIC_API_URL`, and MailHog's HTTP API must be available at
`MAILHOG_URL` (defaults to `http://127.0.0.1:8025`). Then run:

```sh
pnpm test:e2e
```

The test requests a real OTP, reads the six-digit code from MailHog, enters it
in the browser, and checks that login reaches the dashboard.

## Reproduce the AWS Amplify dependency install

The checked-in Amplify preBuild installs the current pnpm release and runs
`pnpm install --frozen-lockfile`. From `frontend`, switch to the Node.js
version used by your Amplify build and run:

```sh
sh scripts/check-amplify-install.sh
```

The check prints the Node.js and pnpm versions and installs from the current
lockfile in a temporary directory with CI mode and a fresh pnpm store. It
leaves your working copy and local `node_modules` alone.

To replay an older deployment, set `AMPLIFY_PNPM_VERSION` to the exact version
from that build. If Amplify sets `NODE_ENV` or registry settings, export the same
values before running the check. The checked-in build uses the default dependency
selection. To test a production-only install separately, pass `--prod`:

```sh
sh scripts/check-amplify-install.sh --prod
```

To check Linux x86-64 dependency selection on a Mac, run the same check in
Docker. Replace `node:24-slim` with a tag that matches the Node.js version from
your build log.

```sh
docker run --rm --platform linux/amd64 \
  --mount "type=bind,source=$PWD,target=/app,readonly" \
  --workdir /app --env AMPLIFY_PNPM_VERSION --env NODE_ENV \
  node:24-slim sh scripts/check-amplify-install.sh
```

## TanStack Query Integration

This example demonstrates how to use TanStack Query with TanStack Start for:

- Server-side data fetching
- Client-side caching and synchronization
- Optimistic updates
- Automatic refetching

## Google sign-in

Create a Web application OAuth client in Google Cloud and register
`https://<frontend-host>/api/oauth/callback/google` as an authorized redirect URI.
Use the same HTTPS origin for the login page and callback so the browser sends
the sign-in cookie.

- On the Go server, set `GOOGLE_CLIENT_ID`, `GOOGLE_CLIENT_SECRET`, and
  `FRONTEND_URI` (the frontend origin). Keep the client secret on the Go server.
- In the frontend build, set `VITE_GOOGLE_CLIENT_ID` to the same client ID and
  `VITE_GOOGLE_REDIRECT_URI` to the full registered callback URL.

Wakana uses a verified Gmail or Google Workspace address to create or link an
account on the first Google sign-in. People who use another email address with
their Google Account can sign in with a Wakana email code. Returning users are
matched by their Google account ID.

## Blog

The public blog lives at `/blog`. Add a Markdown file to `src/content/blog/`
and rebuild the frontend to publish it. Use a lowercase, hyphen-separated
filename such as `my-first-post.md`. The filename becomes the article URL.

Start each post with YAML frontmatter:

```yaml
---
title: My first post
description: A short summary for the article page and search results.
date: 2026-12-28
category: Guides
---
```

Write the article below the frontmatter. The page uses the title as its H1, so
start article sections with H2 headings. GitHub Flavored Markdown is supported.
Posts appear newest first.
