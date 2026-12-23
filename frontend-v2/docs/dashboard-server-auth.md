# Dashboard server-side authentication

TanStack Start reads the Go token from a cookie on the initial request and renders the dashboard with its summaries. The previous flow fetched summaries after the browser restored the token from local storage.

## Implementation

- [x] Move OTP verification to a TanStack server function. Set a host-only `HttpOnly`, `Secure`, `SameSite=Lax` cookie after Go accepts the OTP. Match Go's 24-hour token lifetime. Keep the browser token for existing direct API consumers.
- [x] Clear the cookie and browser session on logout. A fresh sign-in is required for sessions created before this change.
- [x] Add a dashboard summaries server function that validates the dates, reads the cookie, and forwards the token in Go's `token` header. Redirect to sign-in when the cookie is missing or Go rejects the token.
- [x] Add a `/dashboard` index loader that primes React Query using the same query options as the page.
- [x] Guard the dashboard route group by checking for the session cookie before child loaders run. Render the layout optimistically when the cookie is present.
- [x] Keep `/v1/auth/me` in the background and reuse the browser session’s last successful validation for 15 minutes.
- [x] Keep authenticated dashboard HTML and server function responses out of shared caches.
- [x] Load projects, project details, clients, invoices, and invoice details on the server and reuse their queries after hydration. Fetch project card language details as the cards enter view.

## Verification

- [x] Build the frontend and run TypeScript checks with `pnpm build`.
- [x] Verify the cookie, server-rendered summaries, and absence of a duplicate dashboard fetch after hydration in Chromium with a local mock of the Go API.
- [x] Verify client-side date changes, logout, and redirects for missing cookies and tokens rejected by Go. The same browser test covered all three with the mock API.
- [x] Verify the optimistic guard on direct requests and browser navigation. In the Chromium smoke test, fresh sessions skipped `/v1/auth/me`, a stale session made one background request, and the next reload reused that validation.
- [x] Verify projects, clients, and invoices render their data in the initial HTML and reuse the server reads after hydration. The Chromium test also covered detail pages, a missing invoice, and creating a client.
