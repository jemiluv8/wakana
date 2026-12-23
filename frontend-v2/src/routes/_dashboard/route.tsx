import { createFileRoute, Outlet, useMatch } from "@tanstack/react-router";

import { DashboardLayout } from "~/components/layouts/dashboard-layout";

export const Route = createFileRoute("/_dashboard")({
  component: RootComponent,
});

export function RootComponent() {
  const dashboardLoaded = useMatch({
    from: "/_dashboard/dashboard/",
    shouldThrow: false,
    select: (match) => Boolean(match.loaderData),
  });

  return (
    <DashboardLayout serverAuthenticated={dashboardLoaded}>
      <Outlet />
    </DashboardLayout>
  );
}
