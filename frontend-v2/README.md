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

## Reproduce the AWS Amplify dependency install

The checked-in Amplify preBuild installs the current pnpm release and runs
`pnpm install --frozen-lockfile`. From `frontend-v2`, switch to the Node.js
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
