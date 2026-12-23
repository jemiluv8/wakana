import { createFileRoute, Outlet } from "@tanstack/react-router";

import { DashboardLayout } from "~/components/layouts/dashboard-layout";
import { requireSessionCookie } from "~/lib/auth/session.functions";

export const Route = createFileRoute("/_dashboard")({
  beforeLoad: () => requireSessionCookie(),
  headers: () => ({ "Cache-Control": "no-store" }),
  component: RootComponent,
});

export function RootComponent() {
  return (
    <DashboardLayout hasSessionCookie>
      <Outlet />
    </DashboardLayout>
  );
}
