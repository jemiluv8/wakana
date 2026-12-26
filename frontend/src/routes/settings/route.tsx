import { createFileRoute, Outlet } from "@tanstack/react-router";

import { DashboardLayout } from "~/components/layouts/dashboard-layout";
import { SettingsNavigation } from "~/components/settings/settings-navigation";

export const Route = createFileRoute("/settings")({
  component: RouteComponent,
});

function RouteComponent() {
  return (
    <DashboardLayout>
      <div className="flex min-h-[calc(100vh_-_theme(spacing.16))] flex-1 flex-col gap-4 p-4 md:gap-8 md:p-10">
        <div className="mx-auto grid w-full max-w-6xl gap-2">
          <h1 className="text-3xl font-semibold">Settings</h1>
        </div>
        <div className="mx-auto grid w-full max-w-6xl items-start gap-6 md:grid-cols-[180px_1fr] lg:grid-cols-[250px_1fr]">
          <SettingsNavigation />
          <div className="grid min-w-0 gap-6">
            <Outlet />
          </div>
        </div>
      </div>
    </DashboardLayout>
  );
}
