# Protected routes

[DashboardLayout](../src/components/layouts/dashboard-layout.tsx) gates rendering for both the [dashboard route group](../src/routes/_dashboard/route.tsx), which also contains projects, and [settings](../src/routes/settings/route.tsx). These routes already share the layout, so one check covers both.

On a direct visit, the layout shows a spinner while [AuthProvider](../src/lib/providers/auth-provider.tsx) reads the browser session from local storage. Once the session has loaded, signed-in visitors see the requested page. Signed-out visitors see **Not authorized** and a **Sign in** link at the original URL. The public FAQ at `/faqs` is outside this layout.

This follows TanStack Router’s pattern of substituting a view for the protected route’s outlet. TanStack’s example puts the check in a dedicated authenticated route layout. If protected pages start using different layouts, move the check into a shared authenticated parent route so those pages inherit the same behavior. [TanStack Router’s non-redirected authentication guide](https://tanstack.com/router/latest/docs/guide/authenticated-routes#non-redirected-authentication)

The layout check controls what renders after hydration. A parent route’s `beforeLoad` can stop child route loaders before they run. To make that decision on the initial server request, the guard needs a session the server can read. API endpoints and server functions must enforce their own access checks. [TanStack Router’s route guard guide](https://tanstack.com/router/latest/docs/guide/authenticated-routes#the-routebeforeload-option)
