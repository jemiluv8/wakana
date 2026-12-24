# Protected routes

The [dashboard route group](../src/routes/_dashboard/route.tsx), which includes projects, checks for the TanStack session cookie in `beforeLoad`. The check runs before child loaders on the initial server request and on client navigation. A missing cookie redirects to sign-in. With a cookie, the layout renders optimistically and leaves token validation to Go when a page requests protected data. [TanStack Router’s route guard guide](https://tanstack.com/router/latest/docs/guide/authenticated-routes#the-routebeforeload-option)

The dashboard, projects, clients, and invoices read their initial data through TanStack server functions. A shared server helper reads the cookie, forwards the token to Go, and redirects to sign-in if Go returns 401. Route loaders prime React Query so the first render includes the data and hydration reuses it. Project cards fetch their language breakdown as they enter view, and existing client and invoice writes still use the browser session. See the [dashboard server-side authentication checklist](./dashboard-server-auth.md).

[Settings](../src/routes/settings/route.tsx) still shows a spinner while [AuthProvider](../src/lib/providers/auth-provider.tsx) restores the browser session. Signed-out visitors see **Not authorized** and a **Sign in** link at the original URL. The public FAQ at `/faqs` is outside this layout.

`AuthProvider` checks `/v1/auth/me` in the background when the browser session’s last successful validation is at least 15 minutes old. The route guard and summaries loader run independently of that check.
