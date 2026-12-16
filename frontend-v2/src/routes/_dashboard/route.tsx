import { createFileRoute, Outlet } from "@tanstack/react-router";

import { DashboardLayout } from "~/components/layouts/dashboard-layout";

export const Route = createFileRoute("/_dashboard")({
  component: RootComponent,
});

export function RootComponent() {
  return (
    <DashboardLayout>
      <Outlet />
    </DashboardLayout>
  );
}
